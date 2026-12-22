// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package clientconfig

import (
	"sort"
	"strings"
)

// MCPServer is one MCP server definition the library hands to the clients
// that can carry it: a stdio command the client starts.
//
// Only stdio is written. A remote server (url + headers) needs a transport
// field per client, and neither carrier has one yet; add it when a client
// asks for it.
type MCPServer struct {
	Name    string
	Command string
	Args    []string
	Env     map[string]string
}

// mcpFields renders the definition as JSON object members. Each carrier wraps
// them in its own shape: crush wants a leading "type", hermes takes the bare
// object as a YAML flow mapping.
func mcpFields(s MCPServer) string {
	fields := `"command": ` + jsonString(s.Command)
	if len(s.Args) > 0 {
		args := make([]string, len(s.Args))
		for i, a := range s.Args {
			args[i] = jsonString(a)
		}
		fields += `, "args": [` + strings.Join(args, ", ") + `]`
	}
	if len(s.Env) > 0 {
		fields += `, "env": ` + jsonStringMap(s.Env)
	}
	return fields
}

// jsonStringMap renders a string map sorted by key, so a dry run and a write
// produce the same bytes.
func jsonStringMap(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = jsonString(k) + ": " + jsonString(m[k])
	}
	return `{` + strings.Join(parts, ", ") + `}`
}
