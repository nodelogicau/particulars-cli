package dkf

import (
	"strings"
	"testing"
)

func positionsSynthesis(concludes *bool) *Synthesis {
	s := sampleSynthesis()
	s.Method = MethodPositions
	s.Concludes = concludes
	return s
}

func boolPtr(b bool) *bool { return &b }

func TestConcludesRoundTripAndOrder(t *testing.T) {
	for _, v := range []bool{true, false} {
		s := positionsSynthesis(boolPtr(v))
		out, err := Encode(s)
		if err != nil {
			t.Fatal(err)
		}
		keys := strings.Join(topLevelKeys(out), ",")
		if !strings.Contains(keys, "method,concludes,timestamp") {
			t.Fatalf("concludes must sit immediately after method, got %s", keys)
		}
		back, err := Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		syn := back.(*Synthesis)
		if syn.Concludes == nil || *syn.Concludes != v || syn.StrayConcludes != nil {
			t.Fatalf("concludes: %v did not round-trip: %v", v, syn.Concludes)
		}
		if ok, _ := IsCanonical(out); !ok {
			t.Error("encoded synthesis with concludes is not canonical")
		}
		if ps := ValidateSynthesis(s); len(ps) != 0 {
			t.Errorf("valid positions synthesis reported %v", ps)
		}
	}
	out, _ := Encode(positionsSynthesis(nil))
	if strings.Contains(string(out), "concludes") {
		t.Error("a synthesis without the field must emit no concludes key")
	}
}

func TestConcludesDefault(t *testing.T) {
	if !positionsSynthesis(nil).ConcludesOrDefault() {
		t.Error("a positions synthesis without the field is read as concluding")
	}
	if positionsSynthesis(nil).HeldOpen() {
		t.Error("absent is not held open")
	}
	s := positionsSynthesis(boolPtr(false))
	if s.ConcludesOrDefault() || !s.HeldOpen() {
		t.Error("concludes: false is held open")
	}
	if !sampleSynthesis().ConcludesOrDefault() {
		t.Error("a reconciliation concludes")
	}
}

func TestConcludesNotPositions(t *testing.T) {
	for _, m := range []string{MethodReconciliation, MethodQualification, ""} {
		s := sampleSynthesis()
		s.Method = m
		s.Concludes = boolPtr(false)
		if !hasCode(ValidateSynthesis(s), CodeConcludesNotPositions) {
			t.Errorf("concludes on method %q must be concludes_not_positions", m)
		}
	}
}

func TestNonBooleanConcludesStaysReadable(t *testing.T) {
	out, _ := Encode(positionsSynthesis(nil))
	for _, v := range []string{"maybe", `"true"`, "1", "[true]"} {
		doc := strings.Replace(string(out), "method: positions\n", "method: positions\nconcludes: "+v+"\n", 1)
		obj, err := Decode([]byte(doc))
		if err != nil {
			t.Fatalf("concludes: %s made the file unreadable: %v", v, err)
		}
		syn := obj.(*Synthesis)
		if syn.Concludes != nil || syn.StrayConcludes == nil {
			t.Fatalf("concludes: %s must be stray, got %v", v, syn.Concludes)
		}
		ps := ValidateSynthesis(syn)
		found := false
		for _, p := range ps {
			if p.Code == CodeInvalidEnum && p.Field == "concludes" {
				found = true
			}
		}
		if !found {
			t.Errorf("concludes: %s must be invalid_enum on concludes, got %v", v, ps)
		}
		if enc, _ := Encode(syn); strings.Contains(string(enc), "concludes") {
			t.Error("a stray concludes must never be serialised")
		}
	}
}
