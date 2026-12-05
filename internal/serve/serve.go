// Package serve owns the HTTP listener that `particulars serve --http` runs:
// one mux carrying MCP at /mcp and the REST views under /api/ (whichever were
// asked for), the bearer check in front of both, the unauthenticated
// readiness probe, and graceful shutdown. It knows nothing of MCP or of the
// views; it is given their handlers.
package serve

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"
)

// ShutdownGrace bounds how long Run waits for requests in flight once its
// context is cancelled.
const ShutdownGrace = 30 * time.Second

// Options says what to serve.
type Options struct {
	Version string
	// Token, when non-empty, is required as a bearer token on /mcp and /api/.
	Token string
	// MCP, when set, is served at /mcp.
	MCP http.Handler
	// API, when set, is served under /api/.
	API http.Handler
}

// IsLoopback reports whether addr's host is one the server may listen on
// without a token: 127.0.0.1, ::1 or localhost. A missing host means every
// interface, so it is not loopback.
func IsLoopback(addr string) (bool, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false, err
	}
	return loopbackHost(host), nil
}

func loopbackHost(host string) bool {
	switch strings.ToLower(host) {
	case "127.0.0.1", "::1", "localhost":
		return true
	}
	return false
}

// Handler builds the mux. streams, when non-nil, ends the MCP notification
// streams once it is cancelled, so shutdown need not wait them out. Paths not
// served are 404, except /healthz.
func Handler(o Options, streams context.Context) http.Handler {
	mux := http.NewServeMux()
	if o.MCP != nil {
		h := o.MCP
		if streams != nil {
			h = endStreams(streams, h)
		}
		if o.Token != "" {
			h = bearer(o.Token, h, plainUnauthorized)
		}
		mux.Handle("/mcp", h)
	}
	if o.API != nil {
		h := o.API
		if o.Token != "" {
			h = bearer(o.Token, h, jsonUnauthorized)
		} else {
			h = loopbackOnly(h)
		}
		mux.Handle("/api/", h)
	}
	mux.HandleFunc("/healthz", healthz(o.Version))
	return mux
}

// healthz reports readiness and the version, and nothing about the workspace.
func healthz(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
	}
}

// WriteError writes the JSON error body every REST view uses:
// {"error": {"code", "message"}}.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func plainUnauthorized(w http.ResponseWriter) {
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

func jsonUnauthorized(w http.ResponseWriter) {
	WriteError(w, http.StatusUnauthorized, "unauthorized", "a bearer token is required")
}

// bearer refuses a request without the token before it reaches next. Both
// sides are hashed first, so the comparison takes the same time whatever the
// lengths.
func bearer(token string, next http.Handler, refuse func(http.ResponseWriter)) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := ""
		if scheme, cred, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			got = strings.TrimSpace(cred)
		}
		sum := sha256.Sum256([]byte(got))
		if got == "" || subtle.ConstantTimeCompare(sum[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="particulars"`)
			refuse(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// loopbackOnly refuses a request to a tokenless server whose Host is not
// loopback. Such a server listens only on loopback, so a foreign Host means a
// browser was steered there by DNS rebinding to read the workspace; the MCP
// SDK applies the same check to /mcp.
func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if !loopbackHost(strings.Trim(host, "[]")) {
			WriteError(w, http.StatusForbidden, "forbidden", "a server without a token answers only requests addressed to loopback")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// endStreams ends GET requests — the standalone streams that carry only
// server-to-client notifications — when shutdown begins. They never finish on
// their own, so without this every shutdown would wait out the full grace.
// Tool calls arrive by POST and are left to finish.
func endStreams(shutdown context.Context, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			ctx, cancel := context.WithCancel(r.Context())
			defer cancel()
			stop := context.AfterFunc(shutdown, cancel)
			defer stop()
			r = r.WithContext(ctx)
		}
		next.ServeHTTP(w, r)
	})
}

// Run serves Handler on ln until ctx is cancelled. It then stops accepting
// connections, lets requests in flight finish for up to ShutdownGrace, and
// returns nil. A mutating MCP call holds the write lock to completion, so one
// that has started finishes before its request does.
func Run(ctx context.Context, ln net.Listener, o Options) error {
	shutdown, beginShutdown := context.WithCancel(context.Background())
	defer beginShutdown()
	hs := &http.Server{Handler: Handler(o, shutdown), ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- hs.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	beginShutdown()
	sctx, cancel := context.WithTimeout(context.Background(), ShutdownGrace)
	defer cancel()
	if err := hs.Shutdown(sctx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	_ = hs.Close()
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
