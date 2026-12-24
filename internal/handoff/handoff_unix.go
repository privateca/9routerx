//go:build darwin || linux

// 9RouterX — source port and modifications by https://github.com/yanstd888/
package handoff

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func supported() bool { return true }

// Offer is a socket waiting to be handed to the new process.
type Offer struct {
	dir     string // the folder of the unix sockets, only this user's
	pointer string
	ln      *net.UnixListener
}

// sockRoom is the longest path a unix socket here may have: sun_path has 104
// bytes on a Mac and 108 on Linux.
const sockRoom = 100

// sockDir makes the folder, only this user's, the sockets go in: in the
// temporary folder, or in /tmp where that one's path leaves a socket no room (a
// TMPDIR set long; the bind fails with "invalid argument", and the restart went
// back to cutting requests short).
func sockDir() (string, error) {
	var tmp string
	var err error
	for _, root := range []string{"", "/tmp"} {
		if tmp, err = os.MkdirTemp(root, "9routerx-ho-"); err != nil {
			continue
		}
		if len(filepath.Join(tmp, "s")) <= sockRoom {
			break
		}
		_ = os.RemoveAll(tmp)
		tmp, err = "", fmt.Errorf("no folder with room for a socket's path (%s)", os.TempDir())
	}
	if err != nil {
		return "", err
	}
	if err := os.Chmod(tmp, 0o700); err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	return tmp, nil
}

// Open offers the gateway's socket to the next process to run exe on the data
// folder dir.
func Open(dir, exe string) (*Offer, error) {
	tmp, err := sockDir()
	if err != nil {
		return nil, err
	}
	sock := filepath.Join(tmp, "s")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		_ = os.RemoveAll(tmp)
		return nil, err
	}
	o := &Offer{dir: tmp, pointer: filepath.Join(dir, pointerName), ln: ln}
	b, _ := json.Marshal(pointer{PID: os.Getpid(), Sock: sock, Exe: exe, At: time.Now()})
	part := o.pointer + ".tmp"
	if err := os.WriteFile(part, b, 0o600); err != nil {
		o.Close()
		return nil, err
	}
	if err := os.Rename(part, o.pointer); err != nil {
		_ = os.Remove(part)
		o.Close()
		return nil, err
	}
	return o, nil
}

// Dir is a folder of the Offer's own, only this user's.
func (o *Offer) Dir() string { return o.dir }

// Close takes the Offer back: its pointer and sockets are removed.
func (o *Offer) Close() {
	if o == nil {
		return
	}
	// the pointer only while it is still this one's
	if b, err := os.ReadFile(o.pointer); err == nil {
		var p pointer
		if json.Unmarshal(b, &p) == nil && p.PID == os.Getpid() {
			_ = os.Remove(o.pointer)
		}
	}
	_ = o.ln.Close()
	_ = os.RemoveAll(o.dir)
}

// Withdraw removes the pointer, so no later process takes the Offer, and stops
// taking connections; the folder stays for sockets still in use.
func (o *Offer) Withdraw() {
	if b, err := os.ReadFile(o.pointer); err == nil {
		var p pointer
		if json.Unmarshal(b, &p) == nil && p.PID == os.Getpid() {
			_ = os.Remove(o.pointer)
		}
	}
	_ = o.ln.Close()
}

// Conn is the new process, connected to an Offer.
type Conn struct {
	c     *net.UnixConn
	r     *bufio.Reader
	Hello Hello
}

// Accept waits for the new process to connect and say hello, until ctx ends.
func (o *Offer) Accept(ctx context.Context) (*Conn, error) {
	stop := context.AfterFunc(ctx, func() { _ = o.ln.SetDeadline(time.Now()) })
	defer stop()
	for {
		c, err := o.ln.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, err
		}
		if !ownUser(c) {
			_ = c.Close()
			continue
		}
		_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
		r := bufio.NewReader(c)
		line, err := r.ReadBytes('\n')
		var h Hello
		if err != nil || json.Unmarshal(line, &h) != nil || h.PID <= 0 {
			_ = c.Close()
			continue
		}
		_ = c.SetReadDeadline(time.Time{})
		return &Conn{c: c, r: r, Hello: h}, nil
	}
}

// Give sends the listening socket f, with m. The number for the send comes from
// SyscallConn, not Fd: f is a listener's copy sharing the listener's open file
// description (ListenerFile), and Fd puts such a description in blocking mode
// (a socket's File hands out expecting its Fd to be read) — the gateway's own
// accept would then sleep in the syscall once nothing connected, past Close,
// and the handover would never finish.
func (c *Conn) Give(f *os.File, m Meta) error {
	b, _ := json.Marshal(m)
	b = append(b, '\n')
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var fd int
	if err := rc.Control(func(p uintptr) { fd = int(p) }); err != nil {
		return err
	}
	n, oobn, err := c.c.WriteMsgUnix(b, unix.UnixRights(fd), nil)
	if err != nil {
		return err
	}
	if n != len(b) || oobn == 0 {
		return fmt.Errorf("handing the socket over: short write")
	}
	return nil
}

// AwaitAck waits, timeout at most, for the new process to say its gateway
// serves on the socket given. An error is the new one gone or not ready in
// time: the socket is then still this one's to serve.
func (c *Conn) AwaitAck(timeout time.Duration) error {
	_ = c.c.SetReadDeadline(time.Now().Add(timeout))
	line, err := c.r.ReadString('\n')
	if err != nil {
		return fmt.Errorf("the new process didn't say it serves: %w", err)
	}
	if line != ackLine {
		return fmt.Errorf("the new process said %q", strings.TrimSpace(line))
	}
	return nil
}

// Close ends the connection; the new process reads it as the one before gone.
func (c *Conn) Close() { _ = c.c.Close() }

// Taken is the socket handed over, with its Meta.
type Taken struct {
	Listener net.Listener
	Meta     Meta
	c        *net.UnixConn
}

// Take takes the socket the process before this one offers, when it runs exe
// on dir: nil, nil when none does. It waits timeout at most. A listener
// inherited as fd 3 (LISTEN_FDS) is taken first, without an Offer.
func Take(dir, exe string, hello Hello, timeout time.Duration) (*Taken, error) {
	if t, err := takeFromEnv(); t != nil || err != nil {
		return t, err
	}
	p, ok := readPointer(dir, exe)
	if !ok {
		return nil, nil
	}
	deadline := time.Now().Add(timeout)
	d := net.Dialer{Timeout: timeout}
	c, err := d.DialContext(context.Background(), "unix", p.Sock)
	if err != nil {
		return nil, err
	}
	uc := c.(*net.UnixConn)
	fail := func(err error) (*Taken, error) {
		_ = uc.Close()
		return nil, err
	}
	_ = uc.SetDeadline(deadline)
	b, _ := json.Marshal(hello)
	if _, err := uc.Write(append(b, '\n')); err != nil {
		return fail(err)
	}
	buf := make([]byte, 4096)
	oob := make([]byte, unix.CmsgSpace(4))
	n, oobn, _, _, err := uc.ReadMsgUnix(buf, oob)
	if err != nil {
		return fail(err)
	}
	msgs, err := unix.ParseSocketControlMessage(oob[:oobn])
	if err != nil || len(msgs) == 0 {
		return fail(errors.New("no socket came with the handover"))
	}
	fds, err := unix.ParseUnixRights(&msgs[0])
	if err != nil || len(fds) == 0 {
		return fail(errors.New("no socket came with the handover"))
	}
	for _, fd := range fds[1:] {
		_ = unix.Close(fd)
	}
	unix.CloseOnExec(fds[0])
	var m Meta
	if json.Unmarshal([]byte(strings.TrimSpace(string(buf[:n]))), &m) != nil {
		_ = unix.Close(fds[0])
		return fail(errors.New("the handover's details didn't parse"))
	}
	f := os.NewFile(uintptr(fds[0]), "gateway")
	ln, err := net.FileListener(f) // a copy of its own; f is let go
	_ = f.Close()
	if err != nil {
		return fail(err)
	}
	_ = uc.SetDeadline(time.Time{})
	return &Taken{Listener: ln, Meta: m, c: uc}, nil
}

// takeFromEnv wraps a listening socket passed as fd 3 by socket activation
// (LISTEN_FDS=1). LISTEN_PID, when set, must name this process: systemd always
// sets it, and accepting an inherited fd for another pid would trust a number
// this process never asked for.
func takeFromEnv() (*Taken, error) {
	n, _ := strconv.Atoi(os.Getenv("LISTEN_FDS"))
	if n < 1 {
		return nil, nil
	}
	if pid, _ := strconv.Atoi(os.Getenv("LISTEN_PID")); pid != 0 && pid != os.Getpid() {
		return nil, nil
	}
	f := os.NewFile(3, "LISTEN_FDS")
	if f == nil {
		return nil, errors.New("LISTEN_FDS is set but fd 3 is not open")
	}
	ln, err := net.FileListener(f)
	_ = f.Close()
	if err != nil {
		return nil, fmt.Errorf("LISTEN_FDS fd 3: %w", err)
	}
	return &Taken{Listener: ln}, nil
}

// Ack tells the process before that this one serves on the socket.
func (t *Taken) Ack() error {
	if t.c == nil {
		return nil // inherited through LISTEN_FDS: no one to answer
	}
	_ = t.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := t.c.Write([]byte(ackLine))
	_ = t.c.Close()
	return err
}

// Close drops the connection without an ack: the process before keeps serving.
func (t *Taken) Close() {
	if t.c != nil {
		_ = t.c.Close()
	}
}

// ownUser is whether the process at the other end of c runs as this user. The
// folder the socket is in already keeps others out; this is a second look.
func ownUser(c *net.UnixConn) bool {
	raw, err := c.SyscallConn()
	if err != nil {
		return false
	}
	uid := -1
	_ = raw.Control(func(fd uintptr) { uid = peerUID(int(fd)) })
	return uid == os.Getuid()
}

// alive is whether a process pid is running.
func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// The listener this process serves on, and a copy kept open while it runs so a
// restart can hand the port over without ever closing it.
var (
	heldMu   sync.Mutex
	serveLn  net.Listener
	heldFile *os.File
	heldAddr string
)

// ServeListener is the socket taken from the process before, or nil.
func ServeListener() net.Listener {
	heldMu.Lock()
	defer heldMu.Unlock()
	return serveLn
}

// SetServeListener is what Take's result is served on.
func SetServeListener(ln net.Listener) {
	heldMu.Lock()
	defer heldMu.Unlock()
	serveLn = ln
}

// Hold keeps a copy of ln open for the whole run. A restart hands that copy
// over, so the port stays bound between the two processes even after the
// gateway closes its own listener.
func Hold(ln net.Listener) error {
	tcp, ok := ln.(*net.TCPListener)
	if !ok {
		return fmt.Errorf("handoff: %T is not a TCP listener", ln)
	}
	f, err := tcp.File()
	if err != nil {
		return err
	}
	heldMu.Lock()
	defer heldMu.Unlock()
	if heldFile != nil {
		_ = heldFile.Close()
	}
	heldFile, heldAddr = f, ln.Addr().String()
	return nil
}

// Held is whether a socket is ready to be handed over.
func Held() bool {
	heldMu.Lock()
	defer heldMu.Unlock()
	return heldFile != nil
}

// CloseHeld lets go of the copy kept for a handover that will not happen.
func CloseHeld() {
	heldMu.Lock()
	defer heldMu.Unlock()
	if heldFile != nil {
		_ = heldFile.Close()
		heldFile = nil
	}
}

// HandOver offers the held socket to the process spawn starts, and waits for
// it to serve on it. spawn must start the replacement and return without
// exiting: this process still holds the socket until the ack.
func HandOver(dir string, spawn func()) error {
	heldMu.Lock()
	f, addr := heldFile, heldAddr
	heldMu.Unlock()
	if f == nil {
		return errors.New("handoff: no socket is held")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	o, err := Open(dir, exe)
	if err != nil {
		return err
	}
	defer o.Close()
	spawn()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := o.Accept(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Give(f, Meta{Addr: addr, PID: os.Getpid()}); err != nil {
		return err
	}
	if err := c.AwaitAck(10 * time.Second); err != nil {
		return err
	}
	_ = f.Close()
	log.Printf("handoff: the new process serves on %s", addr)
	return nil
}

// self is this process's pid; a test stands in for it, to take its own Offer.
var self = os.Getpid

// pointerName is the pointer file in 9RouterX's data folder.
const pointerName = "handover.json"

// pointerFresh is how long an Offer's pointer is taken: one older is a restart
// that gave up (Offer.Close removes it; a crash may not).
const pointerFresh = 2 * time.Minute

// pointer is what the pointer file says.
type pointer struct {
	PID  int       `json:"pid"`
	Sock string    `json:"sock"`
	Exe  string    `json:"exe"` // the program the new process runs
	At   time.Time `json:"at"`
}

// ackLine is what Ack writes.
const ackLine = "serving\n"

// readPointer is the Offer named in dir for exe, if one is there, fresh, from a
// process still running and not this one.
func readPointer(dir, exe string) (pointer, bool) {
	b, err := os.ReadFile(filepath.Join(dir, pointerName))
	if err != nil {
		return pointer{}, false
	}
	var p pointer
	if json.Unmarshal(b, &p) != nil || p.Sock == "" || p.PID <= 0 || p.PID == self() {
		return pointer{}, false
	}
	if time.Since(p.At) > pointerFresh || p.At.After(time.Now().Add(time.Minute)) {
		return pointer{}, false
	}
	if !sameExe(p.Exe, exe) || !alive(p.PID) {
		return pointer{}, false
	}
	return p, true
}

// sameExe is whether two paths name one program, symlinks followed.
func sameExe(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if r, err := filepath.EvalSymlinks(a); err == nil {
		a = r
	}
	if r, err := filepath.EvalSymlinks(b); err == nil {
		b = r
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
