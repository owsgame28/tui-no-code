package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Spec is one application: its initial state and its screens.
type Spec struct {
	Title   string           `json:"title,omitempty"`
	Theme   string           `json:"theme,omitempty"`
	State   map[string]any   `json:"state,omitempty"`
	Start   string           `json:"start,omitempty"`
	Screens map[string]*Node `json:"screens,omitempty"`
	View    *Node            `json:"view,omitempty"` // shorthand for a single screen
}

// Node is one component in the tree.
type Node struct {
	Type        string              `json:"type"`
	Label       string              `json:"label,omitempty"`
	Text        string              `json:"text,omitempty"` // may contain {{state.path}}
	Bind        string              `json:"bind,omitempty"` // state path the component reads and writes
	Placeholder string              `json:"placeholder,omitempty"`
	Options     []string            `json:"options,omitempty"`
	Columns     []string            `json:"columns,omitempty"`
	Rows        [][]string          `json:"rows,omitempty"`
	Min         float64             `json:"min,omitempty"`
	Max         float64             `json:"max,omitempty"`
	Step        float64             `json:"step,omitempty"`
	Variant     string              `json:"variant,omitempty"` // info, success, warning, error
	Required    bool                `json:"required,omitempty"`
	Visible     string              `json:"visible,omitempty"`  // condition
	Disabled    string              `json:"disabled,omitempty"` // condition
	On          map[string][]Action `json:"on,omitempty"`       // change, press, select
	Children    []*Node             `json:"children,omitempty"`

	key string // position in the tree, set by Load
}

// Action changes state or the screen. Exactly one of the verbs is set.
type Action struct {
	If       string `json:"if,omitempty"`
	Set      string `json:"set,omitempty"`
	Toggle   string `json:"toggle,omitempty"`
	Add      string `json:"add,omitempty"`
	Append   string `json:"append,omitempty"`
	Clear    string `json:"clear,omitempty"`
	Goto     string `json:"goto,omitempty"`
	Notify   string `json:"notify,omitempty"`
	Validate bool   `json:"validate,omitempty"`
	Quit     bool   `json:"quit,omitempty"`
	Value    any    `json:"value,omitempty"`
}

var variants = []string{"", "info", "success", "warning", "error"}

// Load parses and validates a spec. Unknown fields are errors, so a typo in
// the JSON does not silently do nothing.
func Load(data []byte) (*Spec, error) {
	var s Spec
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&s); err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if s.View != nil {
		if len(s.Screens) > 0 {
			return nil, errors.New(`use "view" or "screens", not both`)
		}
		s.Screens = map[string]*Node{"main": s.View}
		s.Start = "main"
	}
	if s.Screens[s.Start] == nil {
		return nil, fmt.Errorf("start screen %q is not defined", s.Start)
	}
	if s.State == nil {
		s.State = map[string]any{}
	}
	names := make([]string, 0, len(s.Screens))
	for n := range s.Screens {
		names = append(names, n)
	}
	sort.Strings(names)
	var errs []error
	for _, n := range names {
		s.check(s.Screens[n], n, &errs)
	}
	return &s, errors.Join(errs...)
}

func (s *Spec) check(n *Node, path string, errs *[]error) {
	fail := func(format string, a ...any) {
		*errs = append(*errs, fmt.Errorf("%s: "+format, append([]any{path}, a...)...))
	}
	if n == nil {
		fail("null component")
		return
	}
	n.key = path
	c, ok := components[n.Type]
	if !ok {
		fail("unknown type %q", n.Type)
		return
	}
	if c.needsOptions && len(n.Options) == 0 {
		fail(`%s needs "options"`, n.Type)
	}
	if n.Type == "tabs" && len(n.Children) != len(n.Options) {
		fail("tabs needs one child per option")
	}
	if !slices.Contains(variants, n.Variant) {
		fail("unknown variant %q", n.Variant)
	}
	for event, actions := range n.On {
		if !slices.Contains(c.events, event) {
			fail("%s has no %q event (has: %s)", n.Type, event, strings.Join(c.events, ", "))
		}
		for i, a := range actions {
			verbs := 0
			for _, set := range []bool{a.Set != "", a.Toggle != "", a.Add != "", a.Append != "", a.Clear != "", a.Goto != "", a.Notify != "", a.Validate, a.Quit} {
				if set {
					verbs++
				}
			}
			if verbs != 1 {
				fail("%s action %d needs exactly one verb, has %d", event, i, verbs)
			}
			if a.Goto != "" && s.Screens[a.Goto] == nil {
				fail("goto unknown screen %q", a.Goto)
			}
		}
	}
	for i, child := range n.Children {
		s.check(child, fmt.Sprintf("%s.%d", path, i), errs)
	}
}
