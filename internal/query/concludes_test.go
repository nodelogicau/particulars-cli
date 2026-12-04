package query

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/nodelogicau/particulars-cli/internal/dkf"
	"github.com/nodelogicau/particulars-cli/internal/store"
)

func boolp(b bool) *bool { return &b }

func th(id string) dkf.Input { return dkf.Input{ID: id, Role: dkf.RoleThesis} }

// positions writes a positions synthesis through the normal write path at the
// given time. concludes nil writes a legacy synthesis without the field.
func (f *fixture) positions(subject string, concludes *bool, at time.Time, inputs ...dkf.Input) *dkf.Synthesis {
	f.t.Helper()
	s := &dkf.Synthesis{ID: dkf.NewID(dkf.TypeSynthesis), Subject: subject, Content: "positions", Inputs: inputs,
		Unresolved: "None identified", Source: dkf.Source{Harness: "test"}, Method: dkf.MethodPositions, Concludes: concludes,
		Timestamp: at, Context: dkf.Context{Scope: dkf.ScopePersonal}}
	if err := f.w.Create(s); err != nil {
		f.t.Fatal(err)
	}
	if err := f.w.UpsertIndex(s); err != nil {
		f.t.Fatal(err)
	}
	return s
}

// rawSynthesis writes s's canonical bytes with edit applied, bypassing the
// write path, then rebuilds the index.
func (f *fixture) rawSynthesis(s *dkf.Synthesis, edit func(string) string) {
	f.t.Helper()
	data, err := dkf.Encode(s)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.w.Dir(dkf.TypeSynthesis), s.ID+".yaml"), []byte(edit(string(data))), 0o644); err != nil {
		f.t.Fatal(err)
	}
	if _, err := f.w.RebuildIndex(); err != nil {
		f.t.Fatal(err)
	}
}

func at(day int) time.Time { return ts.AddDate(0, 0, day) }

func TestValidateConcludesNotPositions(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	s := &dkf.Synthesis{ID: dkf.NewID(dkf.TypeSynthesis), Subject: p.ID, Content: "both", Inputs: []dkf.Input{th(a.ID), th(b.ID)},
		Unresolved: "None identified", Source: dkf.Source{Harness: "test"}, Method: dkf.MethodQualification, Concludes: boolp(false),
		Timestamp: ts, Context: dkf.Context{Scope: dkf.ScopePersonal}}
	f.rawSynthesis(s, func(d string) string { return d })
	fs, err := Validate(f.w)
	if err != nil {
		t.Fatal(err)
	}
	if !fs.HasErrors() || !findingFor(fs, dkf.CodeConcludesNotPositions, s.ID) {
		t.Errorf("want concludes_not_positions: %+v", fs)
	}
	if got := ids(Recall(f.graph(), RecallOptions{Subject: p.ID})); !strings.Contains(got, s.ID) {
		t.Errorf("the synthesis must still be recalled, got %s", got)
	}
}

func TestValidateNonBooleanConcludes(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	s := &dkf.Synthesis{ID: dkf.NewID(dkf.TypeSynthesis), Subject: p.ID, Content: "both", Inputs: []dkf.Input{th(a.ID), th(b.ID)},
		Unresolved: "None identified", Source: dkf.Source{Harness: "test"}, Method: dkf.MethodPositions,
		Timestamp: ts, Context: dkf.Context{Scope: dkf.ScopePersonal}}
	f.rawSynthesis(s, func(d string) string {
		return strings.Replace(d, "method: positions\n", "method: positions\nconcludes: maybe\n", 1)
	})
	fs, err := Validate(f.w)
	if err != nil {
		t.Fatal(err)
	}
	if !fs.HasErrors() || !findingFor(fs, dkf.CodeInvalidEnum, s.ID) {
		t.Errorf("want invalid_enum on concludes: %+v", fs)
	}
	for _, code := range []string{CodeNonCanonical, CodePositionsWithoutConcludes} {
		if findingFor(fs, code, s.ID) {
			t.Errorf("%s must not be reported for a stray concludes", code)
		}
	}
	g := f.graph()
	if got := ids(Recall(g, RecallOptions{Subject: p.ID})); !strings.Contains(got, s.ID) {
		t.Errorf("the synthesis must still be recalled, got %s", got)
	}
	if r := Analyse(g, g.Particular(p.ID)); r.Current != s.ID || len(r.Open) != 0 {
		t.Errorf("a stray concludes reads as absent: %+v", r)
	}
}

func TestPositionsWithoutConcludesIsAggregate(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	for i := 0; i < 12; i++ {
		f.positions(p.ID, nil, at(i), th(a.ID), th(b.ID))
	}
	fs, err := Validate(f.w)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range fs {
		if x.Code == CodePositionsWithoutConcludes {
			n++
			if x.Severity != SeverityInfo {
				t.Errorf("positions_without_concludes is informational, got %s", x.Severity)
			}
		}
	}
	if n != 12 || fs.HasErrors() || !IsCorpusFact(CodePositionsWithoutConcludes) {
		t.Errorf("want twelve aggregated positions_without_concludes and no errors, got %d: %+v", n, fs)
	}
}

func openOf(t *testing.T, f *fixture, subject string) Report {
	t.Helper()
	g := f.graph()
	r := Analyse(g, g.Particular(subject))
	if got := Open(g, subject); strings.Join(got, ",") != strings.Join(r.Open, ",") {
		t.Fatalf("Open and Analyse disagree: %v vs %v", got, r.Open)
	}
	if io := indexOpen(t, f, subject); strings.Join(io, ",") != strings.Join(r.Open, ",") {
		t.Fatalf("open from the index %v differs from open from the files %v", io, r.Open)
	}
	return r
}

// indexOpen computes open for a particular (no merges) from index.yaml
// alone, to show the index carries what open needs.
func indexOpen(t *testing.T, f *fixture, subject string) []string {
	t.Helper()
	idx, _, err := f.w.ReadIndex()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]store.Entry{}
	var cur *store.Entry
	for i, e := range idx.Entries {
		byID[e.ID] = e
		if e.Type != dkf.TypeSynthesis || e.Subject != subject || e.Retracted {
			continue
		}
		if cur == nil || e.Timestamp > cur.Timestamp || (e.Timestamp == cur.Timestamp && e.ID > cur.ID) {
			cur = &idx.Entries[i]
		}
	}
	out := []string{}
	if cur == nil {
		return out
	}
	lineage := map[string]bool{cur.ID: true}
	var walk func(string)
	walk = func(id string) {
		for _, in := range byID[id].Inputs {
			if !lineage[in] {
				lineage[in] = true
				walk(in)
			}
		}
	}
	walk(cur.ID)
	cited := map[string]bool{}
	for id := range lineage {
		if e := byID[id]; e.Type == dkf.TypeSynthesis && e.Concludes != nil {
			for _, in := range e.Inputs {
				cited[in] = true
			}
		}
	}
	for id := range lineage {
		e := byID[id]
		if e.Type == dkf.TypeSynthesis && e.Concludes != nil && !*e.Concludes && !e.Retracted && e.Subject == subject && !cited[id] {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func TestOpenScenarios(t *testing.T) {
	setup := func(t *testing.T) (*fixture, *dkf.Particular, *dkf.Synthesis) {
		f := newFixture(t)
		p := f.particular("P")
		a, b := f.claim(p.ID, "security"), f.claim(p.ID, "leave")
		return f, p, f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	}

	t.Run("held open as current", func(t *testing.T) {
		f, p, hold := setup(t)
		r := openOf(t, f, p.ID)
		if r.Current != hold.ID || strings.Join(r.Open, ",") != hold.ID {
			t.Errorf("want open [%s], got %+v", hold.ID, r)
		}
		if Reportable(r) {
			t.Error("a tension held open is not work")
		}
	})

	t.Run("buried by an unrelated synthesis", func(t *testing.T) {
		f, p, hold := setup(t)
		port := f.claim(p.ID, "port 5432")
		syn := f.synthesisAt(p.ID, "port", at(2), th(hold.ID), th(port.ID))
		r := openOf(t, f, p.ID)
		if r.Current != syn.ID || strings.Join(r.Open, ",") != hold.ID {
			t.Errorf("want current %s and open [%s], got %+v", syn.ID, hold.ID, r)
		}
	})

	t.Run("settled by a conclusion", func(t *testing.T) {
		f, p, hold := setup(t)
		f.positions(p.ID, boolp(true), at(2), th(hold.ID))
		if r := openOf(t, f, p.ID); len(r.Open) != 0 {
			t.Errorf("want open empty, got %v", r.Open)
		}
	})

	t.Run("carried forward", func(t *testing.T) {
		f, p, hold := setup(t)
		c := f.claim(p.ID, "new")
		hold2 := f.positions(p.ID, boolp(false), at(2), th(hold.ID), th(c.ID))
		if r := openOf(t, f, p.ID); strings.Join(r.Open, ",") != hold2.ID {
			t.Errorf("want open [%s], got %v", hold2.ID, r.Open)
		}
	})

	t.Run("not yet absorbed", func(t *testing.T) {
		f, p, hold := setup(t)
		c := f.claim(p.ID, "other")
		f.synthesisAt(p.ID, "other", at(2), th(c.ID))
		r := openOf(t, f, p.ID)
		if len(r.Open) != 0 || !strings.Contains(strings.Join(r.Unsynthesised, ","), hold.ID) {
			t.Errorf("want %s unsynthesised and open empty, got %+v", hold.ID, r)
		}
	})

	t.Run("a later claim", func(t *testing.T) {
		f, p, hold := setup(t)
		c := f.claim(p.ID, "new")
		r := openOf(t, f, p.ID)
		if strings.Join(r.Open, ",") != hold.ID || strings.Join(r.Unsynthesised, ",") != c.ID || r.Priority != 1 || !Reportable(r) {
			t.Errorf("want reported with open [%s], unsynthesised [%s], priority 1, got %+v", hold.ID, c.ID, r)
		}
	})

	t.Run("legacy synthesis without the field", func(t *testing.T) {
		f := newFixture(t)
		p := f.particular("P")
		a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
		leg := f.positions(p.ID, nil, at(1), th(a.ID), th(b.ID))
		if r := openOf(t, f, p.ID); r.Current != leg.ID || len(r.Open) != 0 {
			t.Errorf("want open empty, got %+v", r)
		}
	})

	t.Run("another particular's held tension", func(t *testing.T) {
		f, p, _ := setup(t)
		q := f.particular("Q")
		qa, qb := f.claim(q.ID, "qa"), f.claim(q.ID, "qb")
		qhold := f.positions(q.ID, boolp(false), at(1), th(qa.ID), th(qb.ID))
		f.synthesisAt(p.ID, "cites Q", at(3), th(qhold.ID))
		if r := openOf(t, f, p.ID); len(r.Open) != 0 {
			t.Errorf("Q's held tension must not be open for P, got %v", r.Open)
		}
	})

	t.Run("open across a merge", func(t *testing.T) {
		f := newFixture(t)
		a, b := f.particular("A"), f.particular("B")
		x, y := f.claim(b.ID, "x"), f.claim(b.ID, "y")
		hold := f.positions(b.ID, boolp(false), at(1), th(x.ID), th(y.ID))
		f.merge(a.URI, b.URI)
		g := f.graph()
		if r := Analyse(g, g.Particular(a.ID)); strings.Join(r.Open, ",") != hold.ID {
			t.Errorf("want open [%s] across the merge, got %v", hold.ID, r.Open)
		}
	})

	t.Run("retracted member and retracted citer", func(t *testing.T) {
		f, p, hold := setup(t)
		concl := f.positions(p.ID, boolp(true), at(2), th(hold.ID))
		f.synthesisAt(p.ID, "later", at(3), th(concl.ID))
		f.retract(concl.ID)
		if r := openOf(t, f, p.ID); len(r.Open) != 0 {
			t.Errorf("a retracted citer in the lineage still settles, got %v", r.Open)
		}
		f.retract(hold.ID)
		if r := openOf(t, f, p.ID); len(r.Open) != 0 {
			t.Errorf("a retracted member is never open, got %v", r.Open)
		}
	})

	t.Run("a stray concludes on another method still settles", func(t *testing.T) {
		f, p, hold := setup(t)
		s := &dkf.Synthesis{ID: dkf.NewID(dkf.TypeSynthesis), Subject: p.ID, Content: "fact", Inputs: []dkf.Input{th(hold.ID)},
			Unresolved: "None identified", Source: dkf.Source{Harness: "test"}, Method: dkf.MethodReconciliation, Concludes: boolp(true),
			Timestamp: at(2), Context: dkf.Context{Scope: dkf.ScopePersonal}}
		f.rawSynthesis(s, func(d string) string { return d })
		if r := openOf(t, f, p.ID); len(r.Open) != 0 {
			t.Errorf("the field governs, not the method: want open empty, got %v", r.Open)
		}
	})
}

func TestOpenJSONShape(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	g := f.graph()
	pr, _ := json.Marshal(Analyse(g, g.Particular(p.ID)))
	if !strings.Contains(string(pr), `"open":[]`) {
		t.Errorf("a particular report always carries open: %s", pr)
	}
	hold := f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	sr, err := AnalyseSet(f.graph(), []string{hold.ID, a.ID})
	if err != nil {
		t.Fatal(err)
	}
	js, _ := json.Marshal(sr)
	if strings.Contains(string(js), `"open"`) {
		t.Errorf("a claim-set report carries no open: %s", js)
	}
}

func entryByID(es []Entry, id string) Entry {
	for _, e := range es {
		if e.ID == id {
			return e
		}
	}
	return Entry{}
}

func TestRecallHeldOpenCurrent(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	hold := f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	es := Recall(f.graph(), RecallOptions{Subject: p.ID})
	e := entryByID(es, hold.ID)
	if !e.Current || !e.Open || e.Concludes == nil || *e.Concludes {
		t.Errorf("want current, open, concludes false: %+v", e)
	}
	if HeldOpenCurrent(es) != hold.ID || strings.Join(OpenEntries(es), ",") != hold.ID {
		t.Errorf("want held-open current and open [%s], got %v", hold.ID, OpenEntries(es))
	}
}

func TestRecallBuriedOpen(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	hold := f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	port := f.claim(p.ID, "port")
	syn := f.synthesisAt(p.ID, "port", at(2), th(hold.ID), th(port.ID))
	es := Recall(f.graph(), RecallOptions{Subject: p.ID})
	if c := entryByID(es, syn.ID); !c.Current || c.Open {
		t.Errorf("a reconciliation current is the belief, not open: %+v", c)
	}
	if !entryByID(es, hold.ID).Open || HeldOpenCurrent(es) != "" || strings.Join(OpenEntries(es), ",") != hold.ID {
		t.Errorf("want open [%s] and no held-open current, got %v", hold.ID, OpenEntries(es))
	}
	// Topic recall marks entries by their own class too.
	if !entryByID(Recall(f.graph(), RecallOptions{}), hold.ID).Open {
		t.Error("recall without a subject must still mark open entries")
	}
}

func TestRecallScopeFilterDoesNotLeakOpen(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	es := Recall(f.graph(), RecallOptions{Subject: p.ID, Scope: dkf.ScopePublic})
	if got := OpenEntries(es); len(got) != 0 {
		t.Errorf("a scope filter must not leak open ids, got %v", got)
	}
}

func TestIndexEntriesCarryConcludes(t *testing.T) {
	f := newFixture(t)
	p := f.particular("P")
	a, b := f.claim(p.ID, "A"), f.claim(p.ID, "B")
	hold := f.positions(p.ID, boolp(false), at(1), th(a.ID), th(b.ID))
	leg := f.positions(p.ID, nil, at(2), th(hold.ID))
	idx, data, err := f.w.ReadIndex()
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range idx.Entries {
		switch e.ID {
		case hold.ID:
			if e.Concludes == nil || *e.Concludes {
				t.Errorf("held-open entry must carry concludes: false: %+v", e)
			}
		case leg.ID:
			if e.Concludes != nil {
				t.Errorf("legacy entry must carry no concludes: %+v", e)
			}
		}
	}
	if !strings.Contains(string(data), "  inputs:\n      - "+a.ID+"\n      - "+b.ID+"\n    concludes: false\n") {
		t.Errorf("concludes must follow inputs in the entry:\n%s", data)
	}
}
