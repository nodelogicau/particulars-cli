package query

import (
	"strings"
	"testing"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
)

func openListIDs(es []OpenEntry) string {
	ids := make([]string, len(es))
	for i, e := range es {
		ids[i] = e.Synthesis
	}
	return strings.Join(ids, ",")
}

func TestOpenListScenarios(t *testing.T) {
	setup := func(t *testing.T) (*fixture, *dkf.Particular, *dkf.Claim, *dkf.Claim, *dkf.Synthesis) {
		f := newFixture(t)
		p := f.particular("Project X")
		a, b := f.claim(p.ID, "security"), f.claim(p.ID, "leave")
		return f, p, a, b, f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	}

	t.Run("a held tension is listed", func(t *testing.T) {
		f, p, a, b, hold := setup(t)
		es := OpenList(f.graph(), OpenListOptions{})
		if len(es) != 1 {
			t.Fatalf("want one entry, got %+v", es)
		}
		e := es[0]
		if e.Particular != p.ID || e.Label != "Project X" || e.Synthesis != hold.ID || !e.Current ||
			strings.Join(e.Inputs, ",") != a.ID+","+b.ID || e.Unresolved != "None identified" || !e.Timestamp.Equal(at(1)) {
			t.Errorf("unexpected entry %+v", e)
		}
	})

	t.Run("a carried-forward tension is listed under its class", func(t *testing.T) {
		f, p, _, _, hold := setup(t)
		f.synthesisAt(p.ID, "reconciled", at(2), th(hold.ID))
		es := OpenList(f.graph(), OpenListOptions{})
		if openListIDs(es) != hold.ID || es[0].Current {
			t.Errorf("want %s, not current, got %+v", hold.ID, es)
		}
	})

	t.Run("a settled tension is not listed", func(t *testing.T) {
		f, p, _, _, hold := setup(t)
		f.positions(p.ID, boolp(true), at(2), th(hold.ID))
		if es := OpenList(f.graph(), OpenListOptions{}); len(es) != 0 {
			t.Errorf("want none, got %+v", es)
		}
	})

	t.Run("no open syntheses", func(t *testing.T) {
		f := newFixture(t)
		f.claim(f.particular("Q").ID, "x")
		if es := OpenList(f.graph(), OpenListOptions{}); es == nil || len(es) != 0 {
			t.Errorf("want an empty, non-nil list, got %#v", es)
		}
	})

	t.Run("one particular, longest held first", func(t *testing.T) {
		f, p, _, _, hold := setup(t)
		q := f.particular("Project Y")
		c, d := f.claim(q.ID, "c"), f.claim(q.ID, "d")
		older := f.positions(q.ID, boolp(false), at(0), th(c.ID), th(d.ID))
		g := f.graph()
		if got := openListIDs(OpenList(g, OpenListOptions{})); got != older.ID+","+hold.ID {
			t.Errorf("want %s first, got %s", older.ID, got)
		}
		if got := openListIDs(OpenList(g, OpenListOptions{Subject: p.ID})); got != hold.ID {
			t.Errorf("want only %s, got %s", hold.ID, got)
		}
	})

	t.Run("merged class reported once", func(t *testing.T) {
		f, p, _, _, hold := setup(t)
		q := f.particular("Project X alias")
		f.merge(p.URI, q.URI)
		es := OpenList(f.graph(), OpenListOptions{})
		if openListIDs(es) != hold.ID || len(es[0].Members) != 2 {
			t.Errorf("want one entry with two members, got %+v", es)
		}
	})

	t.Run("scope filter", func(t *testing.T) {
		f, _, _, _, hold := setup(t)
		q := f.particular("Project Y")
		c, d := f.claim(q.ID, "c"), f.claim(q.ID, "d")
		pub := f.positions(q.ID, boolp(false), at(2), th(c.ID), th(d.ID))
		f.promote(dkf.ScopePublic, pub.ID)
		g := f.graph()
		if got := openListIDs(OpenList(g, OpenListOptions{Scope: dkf.ScopePublic})); got != pub.ID {
			t.Errorf("want only %s, got %s", pub.ID, got)
		}
		if got := openListIDs(OpenList(g, OpenListOptions{Scope: dkf.ScopePersonal})); got != hold.ID {
			t.Errorf("want only %s, got %s", hold.ID, got)
		}
	})
}
