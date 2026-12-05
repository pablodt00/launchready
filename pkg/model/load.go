package model

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"

	"gopkg.in/yaml.v3"
)

type Error struct {
	Path string
	Line int
	Msg  string
}

func (e Error) Error() string {
	if e.Line == 0 {
		return fmt.Sprintf("%s: %s", e.Path, e.Msg)
	}
	return fmt.Sprintf("line %d: %s: %s", e.Line, e.Path, e.Msg)
}

// Load parses strictly (unknown fields fail), applies defaults and validates.
func Load(data []byte) (*Model, []Error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, []Error{{Path: "$", Msg: err.Error()}}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Model
	if err := dec.Decode(&m); err != nil {
		return nil, []Error{{Path: "$", Msg: err.Error()}}
	}
	ApplyDefaults(&m)
	errs := Validate(&m)
	for i := range errs {
		errs[i].Line = lineOf(&root, errs[i].Path)
	}
	return &m, errs
}

// lineOf resolves a path like "slos[0].sli" to a line, falling back to the nearest existing parent.
func lineOf(root *yaml.Node, path string) int {
	n := root
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	line := n.Line
	for _, seg := range splitPath(path) {
		var next *yaml.Node
		switch n.Kind {
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == seg {
					next = n.Content[i+1]
					line = n.Content[i].Line
				}
			}
		case yaml.SequenceNode:
			if i, err := strconv.Atoi(seg); err == nil && i < len(n.Content) {
				next = n.Content[i]
				line = next.Line
			}
		}
		if next == nil {
			break
		}
		n = next
	}
	return line
}

func splitPath(p string) []string {
	var out []string
	cur := ""
	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur = ""
		}
	}
	for _, c := range p {
		switch c {
		case '.', '[':
			flush()
		case ']':
			flush()
		default:
			cur += string(c)
		}
	}
	flush()
	return out
}

// Marshal normalizes list order then serializes, so equal models give identical bytes.
func Marshal(m *Model) ([]byte, error) {
	c := *m
	c.SLIs = sorted(c.SLIs, func(x SLI) string { return x.ID })
	c.SLOs = sorted(c.SLOs, func(x SLO) string { return x.ID })
	c.Alerts = sorted(c.Alerts, func(x Alert) string { return x.ID })
	c.Runbooks = sorted(c.Runbooks, func(x Runbook) string { return x.ID })
	c.Assumptions = sorted(c.Assumptions, func(x Assumption) string { return x.ID })
	c.OpenDecisions = sorted(c.OpenDecisions, func(x OpenDecision) string { return x.ID })
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&c); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sorted[T any](in []T, key func(T) string) []T {
	out := append([]T(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}
