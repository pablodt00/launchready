package model

import (
	"fmt"
	"slices"
)

var (
	tiers       = []string{"tier-0", "tier-1", "tier-2", "tier-3"}
	sliTypes    = []string{"availability", "latency", "error-ratio", "freshness", "throughput", "saturation", "custom"}
	windowTypes = []string{"rolling", "calendar"}
	severities  = []string{"warning", "critical"}
	actions     = []string{"notify", "ticket", "page"}
	schedules   = []string{"24x7", "business-hours"}
	kinds       = []string{"symptom", "cause"}
	condTypes   = []string{"burn-rate", "threshold"}
	strategies  = []string{"canary", "blue-green", "flag-based"}
	confidences = []string{"low", "medium", "high"}
)

// ApplyDefaults fills tier-based defaults for omitted fields.
func ApplyDefaults(m *Model) {
	for i := range m.SLOs {
		if m.SLOs[i].Window.Type == "" {
			m.SLOs[i].Window.Type = "rolling"
		}
		if m.SLOs[i].Window.Duration == "" {
			m.SLOs[i].Window.Duration = "30d"
		}
	}
	for i := range m.Alerts {
		if m.Alerts[i].Hours.Schedule == "" {
			m.Alerts[i].Hours.Schedule = "business-hours"
			if m.Service.Tier == "tier-0" || m.Service.Tier == "tier-1" {
				m.Alerts[i].Hours.Schedule = "24x7"
			}
		}
	}
}

type checker struct{ errs []Error }

func (c *checker) add(path, format string, a ...any) {
	c.errs = append(c.errs, Error{Path: path, Msg: fmt.Sprintf(format, a...)})
}

func (c *checker) oneOf(path, v string, allowed []string) {
	if !slices.Contains(allowed, v) {
		c.add(path, "%q is not one of %v", v, allowed)
	}
}

func (c *checker) required(path, v string) bool {
	if v == "" {
		c.add(path, "is required")
	}
	return v != ""
}

func (c *checker) unique(path string, ids []string) map[string]bool {
	seen := map[string]bool{}
	for i, id := range ids {
		p := fmt.Sprintf("%s[%d].id", path, i)
		if !c.required(p, id) {
			continue
		}
		if seen[id] {
			c.add(p, "duplicate id %q", id)
		}
		seen[id] = true
	}
	return seen
}

func ids[T any](in []T, f func(T) string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// Validate checks schema-level and semantic rules; errors carry paths, Load adds line numbers.
func Validate(m *Model) []Error {
	c := &checker{}
	if m.APIVersion != APIVersion {
		c.add("apiVersion", "must be %q, got %q", APIVersion, m.APIVersion)
	}
	c.required("service.name", m.Service.Name)
	c.required("service.owner", m.Service.Owner)
	c.oneOf("service.tier", m.Service.Tier, tiers)

	sliIDs := c.unique("slis", ids(m.SLIs, func(x SLI) string { return x.ID }))
	for i, s := range m.SLIs {
		p := fmt.Sprintf("slis[%d]", i)
		c.oneOf(p+".type", s.Type, sliTypes)
		if s.Signal == "" && len(s.Raw) == 0 {
			c.add(p, "needs a signal or a raw query")
		}
		if s.Type == "latency" && (s.Percentile <= 0 || s.Percentile >= 100) {
			c.add(p+".percentile", "latency SLIs need a percentile between 0 and 100")
		}
	}

	sloIDs := c.unique("slos", ids(m.SLOs, func(x SLO) string { return x.ID }))
	for i, s := range m.SLOs {
		p := fmt.Sprintf("slos[%d]", i)
		if !sliIDs[s.SLI] {
			c.add(p+".sli", "unknown sli %q", s.SLI)
		}
		if s.Target <= 0 || s.Target >= 100 {
			c.add(p+".target", "must be a percentage between 0 and 100 (exclusive)")
		}
		c.oneOf(p+".window.type", s.Window.Type, windowTypes)
	}

	runbookIDs := c.unique("runbooks", ids(m.Runbooks, func(x Runbook) string { return x.ID }))
	alertIDs := c.unique("alerts", ids(m.Alerts, func(x Alert) string { return x.ID }))
	for i, r := range m.Runbooks {
		for j, a := range r.Alerts {
			if !alertIDs[a] {
				c.add(fmt.Sprintf("runbooks[%d].alerts[%d]", i, j), "unknown alert %q", a)
			}
		}
	}
	for i, a := range m.Alerts {
		p := fmt.Sprintf("alerts[%d]", i)
		c.oneOf(p+".kind", a.Kind, kinds)
		c.oneOf(p+".severity", a.Severity, severities)
		c.oneOf(p+".action", a.Action, actions)
		c.oneOf(p+".hours.schedule", a.Hours.Schedule, schedules)
		c.required(p+".route", a.Route)
		c.oneOf(p+".condition.type", a.Condition.Type, condTypes)
		switch a.Condition.Type {
		case "burn-rate":
			if !sloIDs[a.Condition.SLO] {
				c.add(p+".condition.slo", "unknown slo %q", a.Condition.SLO)
			}
			if len(a.Condition.Windows) == 0 {
				c.add(p+".condition.windows", "burn-rate needs at least one window")
			}
		case "threshold":
			c.required(p+".condition.expr", a.Condition.Expr)
		}
		if a.Runbook != "" && !runbookIDs[a.Runbook] {
			c.add(p+".runbook", "unknown runbook %q", a.Runbook)
		}
		if a.Severity == "critical" && a.Runbook == "" {
			c.add(p+".runbook", "critical alerts must reference a runbook")
		}
	}

	if r := m.Rollout; r != nil {
		c.oneOf("rollout.strategy", r.Strategy, strategies)
		if len(r.Stages) == 0 {
			c.add("rollout.stages", "needs at least one stage")
		}
		for i, s := range r.Stages {
			if s.Weight < 1 || s.Weight > 100 {
				c.add(fmt.Sprintf("rollout.stages[%d].weight", i), "must be between 1 and 100")
			}
		}
		for _, set := range []struct {
			name string
			cs   []Criterion
		}{{"promote", r.Promote}, {"kill", r.Kill}} {
			if len(set.cs) == 0 {
				c.add("rollout."+set.name, "needs at least one criterion")
			}
			for i, cr := range set.cs {
				if !sloIDs[cr.SLO] {
					c.add(fmt.Sprintf("rollout.%s[%d].slo", set.name, i), "unknown slo %q", cr.SLO)
				}
			}
		}
	}

	c.unique("assumptions", ids(m.Assumptions, func(x Assumption) string { return x.ID }))
	for i, a := range m.Assumptions {
		c.oneOf(fmt.Sprintf("assumptions[%d].confidence", i), a.Confidence, confidences)
	}
	c.unique("open_decisions", ids(m.OpenDecisions, func(x OpenDecision) string { return x.ID }))
	for i, d := range m.OpenDecisions {
		c.required(fmt.Sprintf("open_decisions[%d].question", i), d.Question)
	}
	return c.errs
}
