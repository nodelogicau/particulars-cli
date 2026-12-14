// Package api serves the read-only REST views under /api/v1/: the same
// views the MCP read tools serve (package view), as plain GET resources for
// a client that needs no model. It is a particulars extension, not part of
// the DKF specification.
//
// Conventions, shared with the other memory stores' servers: bodies are the
// views' JSON; errors are {"error": {"code", "message"}} with the CLI's
// codes; each response carries an ETag hashed from its body and revalidates
// with If-None-Match; only GET and HEAD are allowed; query parameters are
// strict; /api/v1/openapi.json describes the routes.
package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/nodelogicau/particulars-cli/internal/apperr"
	"github.com/nodelogicau/particulars-cli/internal/serve"
	"github.com/nodelogicau/particulars-cli/internal/store"
	"github.com/nodelogicau/particulars-cli/internal/view"
)

//go:embed openapi.json
var openapiDoc []byte

type kind int

const (
	text kind = iota
	boolean
	integer
)

type param struct {
	name     string
	kind     kind
	repeat   bool
	required bool
}

// call is one request's inputs, as a view needs them.
type call struct {
	ctx  context.Context
	ws   *store.Workspace
	path func(string) string
	q    url.Values
}

// loadError marks a failure to read the workspace: the server's fault, never
// the caller's, whatever the underlying code.
type loadError struct{ error }

func (c *call) graph() (*store.Graph, error) {
	g, err := view.Load(c.ws)
	if err != nil {
		return nil, loadError{err}
	}
	return g, nil
}

func (c *call) str(name string) string { return c.q.Get(name) }
func (c *call) on(name string) bool    { return c.q.Get(name) == "true" }
func (c *call) num(name string) int    { n, _ := strconv.Atoi(c.q.Get(name)); return n }

// opt is an optional integer: nil when the parameter is absent.
func (c *call) opt(name string) *int {
	if !c.q.Has(name) {
		return nil
	}
	n := c.num(name)
	return &n
}

type route struct {
	pattern string
	params  []param
	run     func(*call) (view.Result, error)
}

var (
	scope            = param{name: "scope"}
	topic            = param{name: "topic", repeat: true}
	includeRetracted = param{name: "include_retracted", kind: boolean}
	limit            = param{name: "limit", kind: integer}
	entryLimit       = param{name: "entry_limit", kind: integer}
	particular       = param{name: "particular"}
	author           = param{name: "author"}
)

// graphView loads the graph and runs fn over it.
func graphView(fn func(*call, *store.Graph) (view.Result, error)) func(*call) (view.Result, error) {
	return func(c *call) (view.Result, error) {
		g, err := c.graph()
		if err != nil {
			return view.Result{}, err
		}
		return fn(c, g)
	}
}

// routes is the API: every route here is in openapi.json and nothing else is.
var routes = []route{
	{"/api/v1/particulars/{ref}", []param{author, scope, topic, includeRetracted, limit, entryLimit}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Recall(g, view.RecallParams{Particular: c.path("ref"), Author: c.str("author"), Scope: c.str("scope"),
			Topics: c.q["topic"], IncludeRetracted: c.on("include_retracted"), Limit: c.num("limit"), EntryLimit: c.opt("entry_limit")})
	})},
	{"/api/v1/particulars/{ref}/conflicts", nil, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Conflicts(g, view.ConflictParams{Particular: c.path("ref")})
	})},
	{"/api/v1/conflicts", nil, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Conflicts(g, view.ConflictParams{})
	})},
	{"/api/v1/recall", []param{{name: "query"}, topic, author, scope, includeRetracted, limit, entryLimit}, func(c *call) (view.Result, error) {
		p := view.RecallParams{Query: c.str("query"), Author: c.str("author"), Scope: c.str("scope"),
			Topics: c.q["topic"], IncludeRetracted: c.on("include_retracted"), Limit: c.num("limit"), EntryLimit: c.opt("entry_limit")}
		if err := p.Check(); err != nil {
			return view.Result{}, err
		}
		g, err := c.graph()
		if err != nil {
			return view.Result{}, err
		}
		return view.Recall(g, p)
	}},
	{"/api/v1/resolve", []param{{name: "ref", required: true}}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Resolve(g, c.str("ref"))
	})},
	{"/api/v1/objects/{id}", nil, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Show(g, c.path("id"))
	})},
	{"/api/v1/objects/{id}/lineage", []param{{name: "depth", kind: integer}}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Lineage(g, c.path("id"), c.num("depth"))
	})},
	{"/api/v1/unresolved", []param{particular, scope, {name: "include_none", kind: boolean}}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Unresolved(g, view.UnresolvedParams{Particular: c.str("particular"), Scope: c.str("scope"), IncludeNone: c.on("include_none")})
	})},
	{"/api/v1/open", []param{particular, scope}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Open(g, view.OpenParams{Particular: c.str("particular"), Scope: c.str("scope")})
	})},
	{"/api/v1/find", []param{{name: "query", required: true}, particular, limit, scope, author, includeRetracted}, func(c *call) (view.Result, error) {
		p := view.FindParams{Query: c.str("query"), Particular: c.str("particular"), Limit: c.opt("limit"), Scope: c.str("scope"),
			Author: c.str("author"), IncludeRetracted: c.on("include_retracted")}
		if err := p.Check(); err != nil {
			return view.Result{}, err
		}
		g, err := c.graph()
		if err != nil {
			return view.Result{}, err
		}
		return view.Find(g, p)
	}},
	{"/api/v1/topics", []param{particular, scope, includeRetracted}, graphView(func(c *call, g *store.Graph) (view.Result, error) {
		return view.Topics(g, view.TopicsParams{Particular: c.str("particular"), Scope: c.str("scope"), IncludeRetracted: c.on("include_retracted")})
	})},
	{"/api/v1/status", []param{{name: "detail", kind: boolean}}, func(c *call) (view.Result, error) {
		res, err := view.Status(c.ctx, c.ws, c.on("detail"))
		if err != nil {
			return view.Result{}, loadError{err}
		}
		return res, nil
	}},
}

// openapiPath is served from the embedded document, not the route table.
const openapiPath = "/api/v1/openapi.json"

// Handler serves every route under /api/ for ws. version fills in the
// document's info.version.
func Handler(ws *store.Workspace, version string) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range routes {
		mux.HandleFunc(rt.pattern, func(w http.ResponseWriter, r *http.Request) {
			if !allowed(w, r) {
				return
			}
			c := &call{ctx: r.Context(), ws: ws, path: r.PathValue}
			q, err := strict(r.URL.RawQuery, rt.params)
			if err != nil {
				writeErr(w, err)
				return
			}
			c.q = q
			res, err := rt.run(c)
			if err != nil {
				writeErr(w, err)
				return
			}
			writeJSON(w, r, res.Data)
		})
	}
	doc := document(version)
	mux.HandleFunc(openapiPath, func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}
		if _, err := strict(r.URL.RawQuery, nil); err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, r, doc)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		serve.WriteError(w, http.StatusNotFound, "not_found", "no such view: "+r.URL.Path)
	})
	return mux
}

// document is the embedded OpenAPI document with info.version filled in.
func document(version string) any {
	var doc map[string]any
	if err := json.Unmarshal(openapiDoc, &doc); err != nil {
		panic(fmt.Sprintf("api: embedded openapi.json: %v", err))
	}
	if info, ok := doc["info"].(map[string]any); ok && version != "" {
		info["version"] = version
	}
	return doc
}

func allowed(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	serve.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", r.Method+" is not allowed; the API is read-only")
	return false
}

// strict parses raw against the declared parameters: an unknown name, a
// non-repeatable one given twice, a missing required one, or a value of the
// wrong kind is a usage error.
func strict(raw string, params []param) (url.Values, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, apperr.Usage("malformed query: %v", err)
	}
	byName := map[string]param{}
	for _, p := range params {
		byName[p.name] = p
	}
	names := make([]string, 0, len(q))
	for n := range q {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		p, ok := byName[n]
		if !ok {
			return nil, apperr.Usage("unknown parameter %q", n)
		}
		vs := q[n]
		if len(vs) > 1 && !p.repeat {
			return nil, apperr.Usage("parameter %q given %d times; it takes one value", n, len(vs))
		}
		for _, v := range vs {
			switch p.kind {
			case boolean:
				if v != "true" && v != "false" {
					return nil, apperr.Usage("parameter %q must be true or false, got %q", n, v)
				}
			case integer:
				if i, err := strconv.Atoi(v); err != nil || i < 0 {
					return nil, apperr.Usage("parameter %q must be a non-negative integer, got %q", n, v)
				}
			}
		}
	}
	for _, p := range params {
		if p.required && q.Get(p.name) == "" {
			return nil, apperr.Usage("parameter %q is required", p.name)
		}
	}
	return q, nil
}

// statusOf maps an error to its HTTP status and code.
func statusOf(err error) (int, string) {
	var le loadError
	if errors.As(err, &le) {
		return http.StatusInternalServerError, "runtime"
	}
	ae := apperr.Classify(err)
	switch ae.ErrCode {
	case "usage", "invalid":
		return http.StatusBadRequest, ae.ErrCode
	case "not_found":
		return http.StatusNotFound, ae.ErrCode
	}
	return http.StatusInternalServerError, ae.ErrCode
}

func writeErr(w http.ResponseWriter, err error) {
	status, code := statusOf(err)
	serve.WriteError(w, status, code, err.Error())
}

// writeJSON renders v compactly and serves it with an ETag hashed from the
// body, answering a matching If-None-Match with 304.
func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		writeErr(w, err)
		return
	}
	sum := sha256.Sum256(b.Bytes())
	etag := `"` + hex.EncodeToString(sum[:16]) + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "no-cache")
	if matches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(b.Len()))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b.Bytes())
	}
}

// matches reports whether an If-None-Match header names etag. Comparison is
// weak, as RFC 9110 requires for If-None-Match.
func matches(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == "*" || t == etag {
			return true
		}
	}
	return false
}

// Routes lists every path the API serves, for checking the document.
func Routes() []string {
	out := []string{openapiPath}
	for _, rt := range routes {
		out = append(out, rt.pattern)
	}
	return out
}
