package query

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// DefaultFindLimit is the number of entries find keeps when no limit is
// given. find is a particulars extension, so unlike knowledge_recall's
// entry_limit it may have a default.
const DefaultFindLimit = 5

// ExcerptLength is the number of code points of content a found entry
// carries before it is cut with an ellipsis.
const ExcerptLength = 200

// ExcerptLead is how many code points of context an excerpt shows before a
// match that falls beyond the leading excerpt.
const ExcerptLead = 60

// FindOptions filters a find. Subject restricts it to one merge class;
// Limit <= 0 means DefaultFindLimit.
type FindOptions struct {
	Subject          string
	Author           string
	Scope            dkf.Scope
	IncludeRetracted bool
	Limit            int
	// AllTerms keeps only the entries whose folded content contains every
	// distinct query term. Ranking and excerpts are still computed over the
	// whole match set, so the kept entries read exactly as find shows them.
	AllTerms bool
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

// Excerpt is the leading excerpt: content up to ExcerptLength code points,
// cut with "…" beyond.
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
		folded   string
		whole    bool
		contains []bool // per q.terms
		score    float64
	}
	var hits []hit
	for _, root := range roots {
		for _, e := range Recall(g, RecallOptions{Subject: root, Author: opts.Author, Scope: opts.Scope, IncludeRetracted: opts.IncludeRetracted}) {
			ft := fold(e.Content)
			if !q.matches(ft) {
				continue
			}
			h := hit{Entry: e, folded: ft, whole: strings.Contains(ft, q.whole), contains: make([]bool, len(q.terms))}
			for i, t := range q.terms {
				h.contains[i] = strings.Contains(ft, t)
			}
			hits = append(hits, h)
		}
	}
	// df counts, per term, the matching entries that contain it; a term's
	// weight ln(N/df) is 0 when every match contains it.
	df := make([]int, len(q.terms))
	for _, h := range hits {
		for i, c := range h.contains {
			if c {
				df[i]++
			}
		}
	}
	n := float64(len(hits))
	for k := range hits {
		for i, c := range hits[k].contains {
			if c {
				hits[k].score += math.Log(n / float64(df[i]))
			}
		}
	}
	if opts.AllTerms {
		kept := hits[:0]
		for _, h := range hits {
			all := true
			for _, c := range h.contains {
				all = all && c
			}
			if all {
				kept = append(kept, h)
			}
		}
		hits = kept
	}
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.whole != b.whole {
			return a.whole
		}
		if a.score != b.score {
			return a.score > b.score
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
			Open: h.Open, Topics: h.Topics, Timestamp: h.Timestamp, Excerpt: excerptAround(h.Content, h.folded, anchorOf(q, h.whole, h.contains, df), fold), Relations: h.Relations,
		}
		if p := g.Particular(h.Subject); p != nil {
			f.Label = p.Label
		}
		res.Entries = append(res.Entries, f)
	}
	res.Count = len(res.Entries)
	return res
}

// anchorOf is the folded text an excerpt is anchored on: the whole query
// when the entry contains it, otherwise its rarest contained term (lowest
// df, ties to the earlier term in the query).
func anchorOf(q parsedQuery, whole bool, contains []bool, df []int) string {
	if whole {
		return q.whole
	}
	best := -1
	for i, c := range contains {
		if c && (best < 0 || df[i] < df[best]) {
			best = i
		}
	}
	if best < 0 {
		return ""
	}
	return q.terms[best]
}

// excerptAround is the excerpt anchored on the first occurrence of anchor
// in the folded content: the leading excerpt when the occurrence ends within
// it, otherwise ExcerptLength code points starting ExcerptLead before the
// occurrence, with "…" on each side that was cut. Positions are original
// code points: the content is folded rune by rune so each folded byte maps
// back to the rune it came from. Should that fold ever differ from the
// whole-string fold matching used, the leading excerpt is returned.
func excerptAround(content, folded, anchor string, fold func(string) string) string {
	runes := []rune(content)
	if len(runes) <= ExcerptLength || anchor == "" {
		return Excerpt(content)
	}
	var b strings.Builder
	var owner []int
	for i, r := range runes {
		f := fold(string(r))
		b.WriteString(f)
		for range len(f) {
			owner = append(owner, i)
		}
	}
	if b.String() != folded {
		return Excerpt(content)
	}
	at := strings.Index(folded, anchor)
	if at < 0 {
		return Excerpt(content)
	}
	first, last := owner[at], owner[at+len(anchor)-1]
	if last < ExcerptLength {
		return Excerpt(content)
	}
	start := max(0, min(first-ExcerptLead, len(runes)-ExcerptLength))
	out := "…" + string(runes[start:start+ExcerptLength])
	if start+ExcerptLength < len(runes) {
		out += "…"
	}
	return out
}

// Found is what assert --unless-found reports when it writes nothing: the
// entries already recorded on the subject that contain every word.
type Found struct {
	Query   string       `json:"query"`
	Entries []FoundEntry `json:"entries"`
	Count   int          `json:"count"`
	Omitted int          `json:"omitted"`
}

// FindRecorded returns the unretracted entries on subject's merge class,
// of any author and scope, whose content contains every distinct word of
// words — in find order, at most DefaultFindLimit. An empty Entries means
// nothing is recorded and the claim may be written.
func FindRecorded(g *store.Graph, subject, words string) Found {
	r := Find(g, words, FindOptions{Subject: subject, AllTerms: true})
	return Found{Query: r.Query, Entries: r.Entries, Count: r.Count, Omitted: r.Omitted}
}
