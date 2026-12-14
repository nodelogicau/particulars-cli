package query

import (
	"fmt"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

// Retraction is a retracted object's retraction, shaped for output.
type Retraction struct {
	Timestamp string     `json:"timestamp"`
	Reason    string     `json:"reason"`
	Source    dkf.Source `json:"source"`
	// Kind is absent when the file declares none; it is never inferred.
	Kind dkf.RetractionKind `json:"kind,omitempty"`
	// SupersededBy is spelled as lineage spells it, and never expanded.
	SupersededBy string `json:"superseded_by,omitempty"`
}

// Shown is one claim or synthesis whole: a recall entry's fields without the
// marks that depend on the rest of the particular or on a search, which are
// never set here, and the retraction when there is one.
type Shown struct {
	Entry
	Retraction *Retraction `json:"retraction,omitempty"`
}

// Show returns the claim or synthesis with id, retracted or not, or
// store.ErrNotFound when the workspace has none.
func Show(g *store.Graph, id string) (Shown, error) {
	a := g.Assertion(id)
	if a == nil {
		return Shown{}, fmt.Errorf("%s: %w", id, store.ErrNotFound)
	}
	s := Shown{Entry: entryFor(g, a)}
	if r := a.GetRetracted(); r != nil {
		s.Retraction = &Retraction{Timestamp: dkf.FormatTime(r.Timestamp), Reason: r.Reason, Source: r.Source, Kind: r.Kind, SupersededBy: r.SupersededBy}
	}
	return s, nil
}
