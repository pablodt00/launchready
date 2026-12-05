package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExamplesValidate(t *testing.T) {
	files, _ := filepath.Glob("../../examples/*.model.yaml")
	if len(files) != 3 {
		t.Fatalf("want 3 examples, got %d", len(files))
	}
	for _, f := range files {
		if _, errs := Load(read(t, f)); len(errs) > 0 {
			t.Errorf("%s: %v", f, errs)
		}
	}
}

func TestDeterministicAndStable(t *testing.T) {
	m, _ := Load(read(t, "../../examples/http-api.model.yaml"))
	a, err := Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	m2, errs := Load(a)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	b, _ := Marshal(m2)
	if string(a) != string(b) {
		t.Error("marshal is not stable across load/marshal")
	}
	m.Alerts[0], m.Alerts[1] = m.Alerts[1], m.Alerts[0]
	c, _ := Marshal(m)
	if string(a) != string(c) {
		t.Error("marshal depends on list order")
	}
}

func TestBrokenReportsLines(t *testing.T) {
	_, errs := Load(read(t, "../../testdata/broken/refs.model.yaml"))
	want := map[string]int{
		"service.tier":      5,
		"slos[0].sli":       12,
		"alerts[0].runbook": 15,
	}
	got := map[string]int{}
	for _, e := range errs {
		got[e.Path] = e.Line
	}
	for p, l := range want {
		if got[p] != l {
			t.Errorf("%s: want line %d, got %d (%v)", p, l, got[p], errs)
		}
	}
}

func TestUnknownFieldRejected(t *testing.T) {
	_, errs := Load(read(t, "../../testdata/broken/unknown-field.model.yaml"))
	if len(errs) != 1 || !strings.Contains(errs[0].Msg, "line 6") {
		t.Errorf("got %v", errs)
	}
}

func TestSyntaxError(t *testing.T) {
	if _, errs := Load([]byte("a: [")); len(errs) != 1 {
		t.Errorf("got %v", errs)
	}
}

func TestDefaults(t *testing.T) {
	m := &Model{Service: Service{Tier: "tier-1"}, SLOs: []SLO{{}}, Alerts: []Alert{{}, {}}}
	ApplyDefaults(m)
	if m.SLOs[0].Window.Duration != "30d" || m.Alerts[0].Hours.Schedule != "24x7" {
		t.Errorf("bad defaults: %+v", m)
	}
	m = &Model{Service: Service{Tier: "tier-3"}, Alerts: []Alert{{}}}
	ApplyDefaults(m)
	if m.Alerts[0].Hours.Schedule != "business-hours" {
		t.Error("tier-3 should default to business-hours")
	}
}

func TestValidateRules(t *testing.T) {
	m := &Model{
		APIVersion: "bad",
		Service:    Service{Tier: "tier-1"},
		SLIs:       []SLI{{ID: "a", Type: "latency"}, {ID: "a", Type: "availability", Signal: "s"}, {}},
		SLOs:       []SLO{{ID: "o", SLI: "a", Target: 100}},
		Runbooks:   []Runbook{{ID: "r", Alerts: []string{"nope"}}},
		Alerts: []Alert{
			{ID: "b", Condition: Condition{Type: "burn-rate", SLO: "zz"}, Runbook: "gone"},
			{ID: "t", Condition: Condition{Type: "threshold"}},
		},
		Rollout:       &Rollout{Strategy: "x", Stages: []Stage{{Weight: 0}}, Kill: []Criterion{{SLO: "zz"}}},
		Assumptions:   []Assumption{{ID: "p", Confidence: "none"}},
		OpenDecisions: []OpenDecision{{ID: "d"}},
	}
	errs := Validate(m)
	for _, frag := range []string{
		"apiVersion", "service.name", "service.owner", "duplicate id", "needs a signal", "percentile",
		"slos[0].target", "unknown alert", "unknown slo", "burn-rate needs", "unknown runbook",
		"condition.expr", "rollout.strategy", "rollout.stages[0].weight", "rollout.promote",
		"rollout.kill[0].slo", "assumptions[0].confidence", "open_decisions[0].question", "slis[2].id",
	} {
		found := false
		for _, e := range errs {
			if strings.Contains(e.Error(), frag) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing error containing %q", frag)
		}
	}
	empty := &Model{APIVersion: APIVersion, Service: Service{Name: "n", Owner: "o", Tier: "tier-0"}, Rollout: &Rollout{}}
	if len(Validate(empty)) == 0 {
		t.Error("empty rollout should fail")
	}
}

func TestErrorString(t *testing.T) {
	if (Error{Path: "p", Msg: "m"}).Error() != "p: m" || (Error{Path: "p", Line: 3, Msg: "m"}).Error() != "line 3: p: m" {
		t.Error("bad format")
	}
}
