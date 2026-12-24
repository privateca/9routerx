// 9RouterX — source port and modifications by https://github.com/yanstd888/
package handoff

import (
	"errors"
	"os"
)

// Package handoff passes the gateway's listening socket from the process
// restarting to update to the version it started, so the port is never closed
// between them: the new one serves on the same socket, and the old one stops
// accepting and finishes what it has.
//
// The process handing over opens an Offer: a unix socket in a folder only its
// user can enter, named in a pointer file in 9RouterX's data folder. The new
// process Takes it: it connects, says hello, and is sent the listening socket
// (SCM_RIGHTS) with a Meta; once its gateway serves on it, it Acks, and the one
// before lets go. A listener inherited as fd 3 (systemd socket activation,
// LISTEN_FDS) is taken too. Only Unix has this (darwin and linux); elsewhere
// Active is false and a restart waits for the gateway to be idle as before.

// Env is the opt-in: with it set to 1, a restart hands the socket over.
const Env = "9ROUTERX_HANDOFF"

// Enabled is whether the operator opted in. It says nothing about whether this
// platform can do it; Active does.
func Enabled() bool { return os.Getenv(Env) == "1" }

// Active is whether this run can hand its socket over: the operator opted in
// and the platform has the unix path.
func Active() bool { return Enabled() && supported() }

// ErrUnsupported is Open's error where a socket can't be handed to another
// process (Windows).
var ErrUnsupported = errors.New("handing the gateway over isn't supported here")

// Hello is what the new process says it is.
type Hello struct {
	PID     int    `json:"pid"`
	Version string `json:"version"`
}

// Meta comes with the socket handed over.
type Meta struct {
	// Addr is where the socket listens.
	Addr string `json:"addr"`
	// PID is the process handing over.
	PID int `json:"pid"`
}
