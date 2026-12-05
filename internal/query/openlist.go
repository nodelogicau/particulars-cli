package query

import (
	"sort"
	"time"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// OpenEntry is one held-open synthesis: a member of its class's open set.
type OpenEntry struct {
	Particular string    `json:"particular"`
	Label      string    `json:"label"`
	URI        string    `json:"uri"`
	Members    []string  `json:"members,omitempty"` // all class members when > 1
	Synthesis  string    `json:"synthesis"`
	Timestamp  time.Time `json:"timestamp"`
	Current    bool      `json:"current"` // the class's current synthesis is held open
	Inputs     []string  `json:"inputs"`  // direct inputs, in file order
	Unresolved string    `json:"unresolved"`
}

// OpenListOptions narrows an OpenList.
type OpenListOptions struct {
	Subject string    // a particular id; "" for every class
	Scope   dkf.Scope // effective scope of the open synthesis; "" for any
}

// OpenList lists the members of every class's open set (or the class of
// opts.Subject), longest held first. open is exactly what Analyse computes,
// so the listing agrees with conflicts and recall.
func OpenList(g *store.Graph, opts OpenListOptions) []OpenEntry {
	out := []OpenEntry{}
	for _, p := range classTargets(g, opts.Subject) {
		r := Analyse(g, p)
		for _, id := range r.Open {
			s, ok := g.Assertion(id).(*dkf.Synthesis)
			if !ok {
				continue
			}
			if opts.Scope != "" && g.EffectiveScope(id) != opts.Scope {
				continue
			}
			inputs := make([]string, len(s.Inputs))
			for i, in := range s.Inputs {
				inputs[i] = in.ID
			}
			out = append(out, OpenEntry{
				Particular: r.Particular, Label: r.Label, URI: r.URI, Members: r.Members,
				Synthesis: id, Timestamp: s.Timestamp, Current: id == r.Current,
				Inputs: inputs, Unresolved: s.Unresolved,
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Timestamp.Equal(out[j].Timestamp) {
			return out[i].Timestamp.Before(out[j].Timestamp)
		}
		return out[i].Synthesis < out[j].Synthesis
	})
	return out
}
