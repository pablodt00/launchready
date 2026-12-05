package model

const APIVersion = "launchready.dev/v1alpha1"

type Model struct {
	APIVersion    string         `yaml:"apiVersion" json:"apiVersion"`
	Service       Service        `yaml:"service" json:"service"`
	SLIs          []SLI          `yaml:"slis,omitempty" json:"slis,omitempty"`
	SLOs          []SLO          `yaml:"slos,omitempty" json:"slos,omitempty"`
	Alerts        []Alert        `yaml:"alerts,omitempty" json:"alerts,omitempty"`
	Runbooks      []Runbook      `yaml:"runbooks,omitempty" json:"runbooks,omitempty"`
	Rollout       *Rollout       `yaml:"rollout,omitempty" json:"rollout,omitempty"`
	Assumptions   []Assumption   `yaml:"assumptions,omitempty" json:"assumptions,omitempty"`
	OpenDecisions []OpenDecision `yaml:"open_decisions,omitempty" json:"open_decisions,omitempty"`
}

type Service struct {
	Name         string            `yaml:"name" json:"name"`
	Owner        string            `yaml:"owner" json:"owner"`
	Tier         string            `yaml:"tier" json:"tier"`
	Dependencies []string          `yaml:"dependencies,omitempty" json:"dependencies,omitempty"`
	Environments []string          `yaml:"environments,omitempty" json:"environments,omitempty"`
	Links        map[string]string `yaml:"links,omitempty" json:"links,omitempty"`
}

type SLI struct {
	ID         string            `yaml:"id" json:"id"`
	Type       string            `yaml:"type" json:"type"`
	Signal     string            `yaml:"signal,omitempty" json:"signal,omitempty"`
	Filters    map[string]string `yaml:"filters,omitempty" json:"filters,omitempty"`
	Good       string            `yaml:"good,omitempty" json:"good,omitempty"`
	Total      string            `yaml:"total,omitempty" json:"total,omitempty"`
	Percentile float64           `yaml:"percentile,omitempty" json:"percentile,omitempty"`
	Raw        map[string]string `yaml:"raw,omitempty" json:"raw,omitempty"`
}

type SLO struct {
	ID     string  `yaml:"id" json:"id"`
	SLI    string  `yaml:"sli" json:"sli"`
	Target float64 `yaml:"target" json:"target"`
	Window Window  `yaml:"window,omitempty" json:"window,omitempty"`
}

type Window struct {
	Type     string `yaml:"type,omitempty" json:"type,omitempty"`
	Duration string `yaml:"duration,omitempty" json:"duration,omitempty"`
}

type Alert struct {
	ID         string     `yaml:"id" json:"id"`
	Kind       string     `yaml:"kind" json:"kind"`
	Severity   string     `yaml:"severity" json:"severity"`
	Action     string     `yaml:"action" json:"action"`
	Route      string     `yaml:"route" json:"route"`
	Hours      Hours      `yaml:"hours,omitempty" json:"hours,omitempty"`
	Escalation Escalation `yaml:"escalation,omitempty" json:"escalation,omitempty"`
	Condition  Condition  `yaml:"condition" json:"condition"`
	Runbook    string     `yaml:"runbook,omitempty" json:"runbook,omitempty"`
}

type Hours struct {
	Schedule string `yaml:"schedule,omitempty" json:"schedule,omitempty"`
	Timezone string `yaml:"timezone,omitempty" json:"timezone,omitempty"`
}

type Escalation struct {
	AckTimeout string `yaml:"ack_timeout,omitempty" json:"ack_timeout,omitempty"`
	Next       string `yaml:"next,omitempty" json:"next,omitempty"`
}

type Condition struct {
	Type    string       `yaml:"type" json:"type"`
	SLO     string       `yaml:"slo,omitempty" json:"slo,omitempty"`
	Windows []BurnWindow `yaml:"windows,omitempty" json:"windows,omitempty"`
	Expr    string       `yaml:"expr,omitempty" json:"expr,omitempty"`
}

type BurnWindow struct {
	Long  string  `yaml:"long" json:"long"`
	Short string  `yaml:"short" json:"short"`
	Rate  float64 `yaml:"rate" json:"rate"`
}

type Runbook struct {
	ID       string   `yaml:"id" json:"id"`
	URL      string   `yaml:"url,omitempty" json:"url,omitempty"`
	Alerts   []string `yaml:"alerts,omitempty" json:"alerts,omitempty"`
	Sections []string `yaml:"sections,omitempty" json:"sections,omitempty"`
	Todo     []string `yaml:"todo,omitempty" json:"todo,omitempty"`
}

type Rollout struct {
	Strategy string      `yaml:"strategy" json:"strategy"`
	Stages   []Stage     `yaml:"stages" json:"stages"`
	Promote  []Criterion `yaml:"promote" json:"promote"`
	Kill     []Criterion `yaml:"kill" json:"kill"`
	Rollback string      `yaml:"rollback,omitempty" json:"rollback,omitempty"`
}

type Stage struct {
	Weight      int    `yaml:"weight" json:"weight"`
	MinDuration string `yaml:"min_duration,omitempty" json:"min_duration,omitempty"`
	Audience    string `yaml:"audience,omitempty" json:"audience,omitempty"`
}

type Criterion struct {
	SLO       string `yaml:"slo" json:"slo"`
	Condition string `yaml:"condition,omitempty" json:"condition,omitempty"`
}

type Assumption struct {
	ID         string `yaml:"id" json:"id"`
	Text       string `yaml:"text" json:"text"`
	Confidence string `yaml:"confidence" json:"confidence"`
}

type OpenDecision struct {
	ID       string `yaml:"id" json:"id"`
	Question string `yaml:"question" json:"question"`
	Owner    string `yaml:"owner,omitempty" json:"owner,omitempty"`
}
