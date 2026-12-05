package mcp

import (
	"context"
	"net"
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/serve"
)

// RemoteHarness is source.harness for an HTTP session whose handshake names
// no client: the caller is remote, so its writes must not read as the
// person's own unattributed act.
const RemoteHarness = "http"

// ShutdownGrace bounds how long RunHTTP waits for requests in flight.
const ShutdownGrace = serve.ShutdownGrace

// IsLoopback reports whether addr's host is loopback; see serve.IsLoopback.
func IsLoopback(addr string) (bool, error) { return serve.IsLoopback(addr) }

// StreamableHandler is the bare MCP Streamable HTTP handler, with no
// authentication: every session is served by this one server, so all share
// the workspace and the write lock. serve.Handler mounts it at /mcp behind
// the bearer check.
//
// The handler is for a server built with Options.Remote; one built without
// it would record a nameless remote session with no harness.
func (s *Server) StreamableHandler(token string) http.Handler {
	return sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.srv }, &sdk.StreamableHTTPOptions{
		// The SDK rejects a loopback request whose Host is not loopback, to
		// stop DNS rebinding reaching a tokenless local server. A token
		// already stops that, and a proxy in front of the server — common in
		// a container — forwards from loopback with the public Host.
		DisableLocalhostProtection: token != "",
	})
}

// HTTPOptions is what serve needs to put this server at /mcp.
func (s *Server) HTTPOptions(token string) serve.Options {
	return serve.Options{Version: s.opts.Version, Token: token, MCP: s.StreamableHandler(token)}
}

// HTTPHandler serves MCP at /mcp and /healthz alone; see serve.Handler.
func (s *Server) HTTPHandler(token string) http.Handler {
	return serve.Handler(s.HTTPOptions(token), nil)
}

// RunHTTP serves MCP alone on ln until ctx is cancelled; see serve.Run.
func (s *Server) RunHTTP(ctx context.Context, ln net.Listener, token string) error {
	return serve.Run(ctx, ln, s.HTTPOptions(token))
}
