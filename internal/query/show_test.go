package query

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

func shownJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func mustShow(t *testing.T, g *store.Graph, id string) Shown {
	t.Helper()
	s, err := Show(g, id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Every object of a varied workspace is shown with exactly the fields its
// recall entry has, less the marks show never gives, so a field added to one
// can't be missed in the other.
func TestShowSharesRecallsFields(t *testing.T) {
	f := newFixture(t)
	p := f.particular("Project X")
	a := f.docClaim(p.ID, "uses Postgres", dkf.Document{Ref: "docs/db.md", Quote: "we run Postgres"}, dkf.ScopePersonal)
	b := f.claim(p.ID, "uses MySQL", "db", "ops")
	i := f.inferred(p.ID, "is relational", a.ID, b.ID)
	concludes := false
	f.positions(p.ID, &concludes, day(1), in(a.ID, dkf.RoleThesis), in(b.ID, dkf.RoleAntithesis))
	f.synthesisAt(p.ID, "Postgres it is", day(2), in(a.ID, dkf.RoleThesis), in(i.ID, dkf.RoleAntithesis))
	f.promote(dkf.ScopePublic, a.ID)
	f.retract(b.ID)
	g := f.graph()

	entries := Recall(g, RecallOptions{Subject: p.ID, IncludeRetracted: true})
	if len(entries) != 5 {
		t.Fatalf("want 5 entries, got %d", len(entries))
	}
	for _, e := range entries {
		want := shownJSON(t, e)
		for _, k := range []string{"current", "unsynthesised", "open", "relations", "matched"} {
			delete(want, k)
		}
		got := shownJSON(t, mustShow(t, g, e.ID))
		if _, ok := got["retraction"]; ok != e.Retracted {
			t.Errorf("%s: retraction present %v, retracted %v", e.ID, ok, e.Retracted)
		}
		delete(got, "retraction")
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: show and recall differ\nshow:   %v\nrecall: %v", e.ID, got, want)
		}
	}
	if s := mustShow(t, g, a.ID); s.Scope != dkf.ScopePublic {
		t.Errorf("a promoted claim's scope: %s", s.Scope)
	}
}

func TestShowRetraction(t *testing.T) {
	f := newFixture(t)
	p := f.particular("Project X")
	old, plain, next := f.claim(p.ID, "ran on 14"), f.claim(p.ID, "ran on 13"), f.claim(p.ID, "runs on 16")
	for _, r := range []struct {
		id   string
		kind dkf.RetractionKind
	}{{old.ID, dkf.KindSupersession}, {plain.ID, ""}} {
		if _, err := f.w.Retract(r.id, &dkf.Retracted{Timestamp: day(3), Reason: "upgraded\nin March", Source: dkf.Source{Author: "ada", Harness: "claude"}, Kind: r.kind, SupersededBy: next.ID}); err != nil {
			t.Fatal(err)
		}
	}
	g := f.graph()

	s := mustShow(t, g, old.ID)
	want := &Retraction{Timestamp: dkf.FormatTime(day(3)), Reason: "upgraded\nin March", Source: dkf.Source{Author: "ada", Harness: "claude"}, Kind: dkf.KindSupersession, SupersededBy: next.ID}
	if !s.Retracted || !reflect.DeepEqual(s.Retraction, want) {
		t.Errorf("retraction: %+v, want %+v", s.Retraction, want)
	}
	if s.Source.Author != "ben" {
		t.Errorf("the claim's own source must stay its asserter: %+v", s.Source)
	}
	r := shownJSON(t, mustShow(t, g, plain.ID))["retraction"].(map[string]any)
	if _, ok := r["kind"]; ok || r["superseded_by"] != next.ID {
		t.Errorf("an undeclared kind must be absent: %v", r)
	}
}

func TestShowUnknown(t *testing.T) {
	if _, err := Show(newFixture(t).graph(), dkf.NewID(dkf.TypeClaim)); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}
