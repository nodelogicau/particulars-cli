package query

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// DefaultFindLimit is the number of entries find keeps when no limit is
// given. find is a particulars extension, so unlike knowledge_recall's
// entry_limit it may have a default.
const DefaultFindLimit = 10

// ExcerptLength is the number of code points of content a found entry
// carries before it is cut with an ellipsis.
const ExcerptLength = 200

// FindOptions filters a find. Subject restricts it to one merge class;
// Limit <= 0 means DefaultFindLimit.
type FindOptions struct {
	Subject          string
	Author           string
	Scope            dkf.Scope
	IncludeRetracted bool
	Limit            int
}

// FoundEntry is a matching claim or synthesis, compact: enough to tell
// whether it says what the caller is about to write, and the id to fetch
// the rest.
type FoundEntry struct {
	ID            string   `json:"id"`
	Type          dkf.Type `json:"type"`
	Subject       string   `json:"subject"`
	Label         string   `json:"label"`
	Current       bool     `json:"current,omitempty"`
	Unsynthesised bool     `json:"unsynthesised,omitempty"`
	Open          bool     `json:"open,omitempty"`
	Topics        []string `json:"topics,omitempty"`
	Timestamp     string   `json:"timestamp"`
	Excerpt       string   `json:"excerpt"`
	Relations     []string `json:"relations,omitempty"`
}

// NamedParticular is a class the query names exactly by label or alias.
type NamedParticular struct {
	Particular string     `json:"particular"`
	Label      string     `json:"label"`
	Resolution Resolution `json:"resolution"`
}

// FindResult is the response of find.
type FindResult struct {
	Query       string            `json:"query"`
	Particulars []NamedParticular `json:"particulars"`
	Entries     []FoundEntry      `json:"entries"`
	Count       int               `json:"count"`
	Omitted     int               `json:"omitted"`
}

// Excerpt is content up to ExcerptLength code points, cut with "…" beyond.
func Excerpt(content string) string {
	if utf8.RuneCountInString(content) <= ExcerptLength {
		return content
	}
	n := 0
	for i := range content {
		if n == ExcerptLength {
			return content[:i] + "…"
		}
		n++
	}
	return content
}

// Find returns the claims and syntheses whose content matches text under
// the recall-by-query baseline — exactly the entries recall by query marks
// matched — ranked by their own match, compact.
func Find(g *store.Graph, text string, opts FindOptions) FindResult {
	limit := opts.Limit
	if limit <= 0 {
		limit = DefaultFindLimit
	}
	fold := newFolder()
	q := parseQuery(text, fold)
	res := FindResult{Query: text, Particulars: []NamedParticular{}, Entries: []FoundEntry{}}

	var roots []string
	if opts.Subject != "" {
		roots = []string{g.ClassOf(opts.Subject)[0]}
	} else {
		cands := resolveQuery(g, q, fold)
		var named []candidate
		for _, c := range cands {
			roots = append(roots, c.root)
			if c.resolution != ResolutionLexical {
				named = append(named, c)
			}
		}
		sort.Slice(named, func(i, j int) bool {
			a, b := named[i], named[j]
			if ra, rb := resolutionRank[a.resolution], resolutionRank[b.resolution]; ra != rb {
				return ra < rb
			}
			if a.exactLen != b.exactLen {
				return a.exactLen > b.exactLen
			}
			return a.root < b.root
		})
		for _, c := range named {
			np := NamedParticular{Particular: c.root, Resolution: c.resolution}
			if p := g.Particular(c.root); p != nil {
				np.Label = p.Label
			}
			res.Particulars = append(res.Particulars, np)
		}
	}

	type hit struct {
		Entry
		whole bool
		terms int
	}
	var hits []hit
	for _, root := range roots {
		for _, e := range Recall(g, RecallOptions{Subject: root, Author: opts.Author, Scope: opts.Scope, IncludeRetracted: opts.IncludeRetracted}) {
			ft := fold(e.Content)
			if !q.matches(ft) {
				continue
			}
			h := hit{Entry: e, whole: strings.Contains(ft, q.whole)}
			for _, t := range q.terms {
				if strings.Contains(ft, t) {
					h.terms++
				}
			}
			hits = append(hits, h)
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.whole != b.whole {
			return a.whole
		}
		if a.terms != b.terms {
			return a.terms > b.terms
		}
		if !a.at.Equal(b.at) {
			return a.at.After(b.at)
		}
		return a.ID > b.ID
	})
	if len(hits) > limit {
		res.Omitted = len(hits) - limit
		hits = hits[:limit]
	}
	for _, h := range hits {
		f := FoundEntry{
			ID: h.ID, Type: h.Type, Subject: h.Subject, Current: h.Current, Unsynthesised: h.Unsynthesised,
			Open: h.Open, Topics: h.Topics, Timestamp: h.Timestamp, Excerpt: Excerpt(h.Content), Relations: h.Relations,
		}
		if p := g.Particular(h.Subject); p != nil {
			f.Label = p.Label
		}
		res.Entries = append(res.Entries, f)
	}
	res.Count = len(res.Entries)
	return res
}
