package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ows4444/tui"
	"github.com/ows4444/tui/ansi"
	"github.com/ows4444/tui/theme"
)

const marker = "› "

// App is the single tui.Model that interprets a Spec.
type App struct {
	spec    *Spec
	state   map[string]any
	theme   theme.Theme
	screen  string
	widgets map[string]widget
	seen    map[string]string // state value each widget last reflected
	secret  map[string]bool   // bind paths of password fields
	focus   string            // key of the focused node
	invalid map[string]bool
	notice  string
	width   int
	height  int
}

// fired is a widget event that arrived through a Cmd (button, menu, table).
type fired struct{ key, event string }

func New(s *Spec) *App {
	a := &App{
		spec: s, state: s.State, screen: s.Start, theme: theme.DarkTheme(),
		widgets: map[string]widget{}, seen: map[string]string{},
		secret: map[string]bool{}, invalid: map[string]bool{}, width: 80, height: 24,
	}
	if t, ok := theme.Preset(s.Theme); ok {
		a.theme = t
	}
	var build func(*Node)
	build = func(n *Node) {
		if c := components[n.Type]; c.make != nil {
			a.widgets[n.key] = c.make(n, a.theme)
		}
		if n.Type == "password" {
			a.secret[n.Bind] = true
		}
		for _, c := range n.Children {
			build(c)
		}
	}
	for _, n := range s.Screens {
		build(n)
	}
	a.sync()
	a.fixFocus()
	return a
}

// State returns the current state with password values redacted.
func (a *App) State() map[string]any {
	b, _ := json.Marshal(a.state)
	out := map[string]any{}
	_ = json.Unmarshal(b, &out)
	for p := range a.secret {
		if p != "" && truthy(get(out, p)) {
			set(out, p, "[redacted]")
		}
	}
	return out
}

func (a *App) Init() tui.Cmd { return nil }

func (a *App) walk(n *Node, visit func(*Node)) {
	if n.Visible != "" && !eval(a.state, n.Visible) {
		return
	}
	visit(n)
	if n.Type == "tabs" {
		i := a.tab(n)
		a.walk(n.Children[i], visit)
		return
	}
	for _, c := range n.Children {
		a.walk(c, visit)
	}
}

func (a *App) tab(n *Node) int {
	i := int(num(a.widgets[n.key].value()))
	return min(max(i, 0), len(n.Children)-1)
}

// focusable lists the visible, enabled widgets of the screen in tree order.
func (a *App) focusable() []*Node {
	var out []*Node
	a.walk(a.spec.Screens[a.screen], func(n *Node) {
		if a.widgets[n.key] != nil && (n.Disabled == "" || !eval(a.state, n.Disabled)) {
			out = append(out, n)
		}
	})
	return out
}

func (a *App) index(nodes []*Node) int {
	return slices.IndexFunc(nodes, func(n *Node) bool { return n.key == a.focus })
}

func (a *App) fixFocus() {
	if f := a.focusable(); a.index(f) < 0 {
		a.focus = ""
		if len(f) > 0 {
			a.focus = f[0].key
		}
	}
}

// sync pushes state into widgets whose bound value changed.
func (a *App) sync() {
	var visit func(*Node)
	visit = func(n *Node) {
		if w := a.widgets[n.key]; w != nil && n.Bind != "" {
			var v any = get(a.state, n.Bind)
			if n.Type == "datatable" {
				v = rows(a, n)
			}
			b, _ := json.Marshal(v)
			if a.seen[n.key] != string(b) {
				a.seen[n.key] = string(b)
				if v != nil {
					w.load(v)
				}
			}
		}
		for _, c := range n.Children {
			visit(c)
		}
	}
	for _, n := range a.spec.Screens {
		visit(n)
	}
}

func (a *App) Update(msg tui.Msg) (tui.Model, tui.Cmd) {
	switch m := msg.(type) {
	case tui.ResizeMsg:
		a.width, a.height = m.Width, m.Height
		return a, nil
	case fired:
		cmd := a.dispatch(m.key, m.event)
		return a, cmd
	case tui.Key:
		a.notice = ""
		if m.Type == tui.KeyCtrlC {
			return a, tui.Quit()
		}
		f := a.focusable()
		if m.Type == tui.KeyTab && len(f) > 0 {
			d := 1
			if m.Mod.Shift() {
				d = -1
			}
			a.focus = f[(max(a.index(f), 0)+d+len(f))%len(f)].key
			return a, nil
		}
		i := a.index(f)
		if i < 0 {
			if m.Type == tui.KeyEsc {
				return a, tui.Quit()
			}
			return a, nil
		}
		return a, a.key(f[i], m)
	case tui.PasteEvent:
		f := a.focusable()
		if i := a.index(f); i >= 0 {
			return a, a.key(f[i], m)
		}
	}
	return a, nil
}

func (a *App) key(n *Node, msg tui.Msg) tui.Cmd {
	w := a.widgets[n.key]
	// Widgets ignore keys until focused, and view is what focuses them.
	shown := w.view(a.width, true)
	// An open dropdown uses Esc to close; otherwise Esc quits.
	if k, ok := msg.(tui.Key); ok && k.Type == tui.KeyEsc && !(n.Type == "select" && strings.Contains(shown, "\n")) {
		return tui.Quit()
	}
	before, _ := json.Marshal(w.value())
	cmd := w.update(msg)
	switch n.Type {
	case "button", "menu", "datatable":
		// These report a press or selection through a Cmd.
		if cmd == nil {
			return nil
		}
		event := "select"
		if n.Type == "button" {
			event = "press"
		}
		key := n.key
		return func() tui.Msg {
			if cmd() == nil {
				return nil
			}
			return fired{key, event}
		}
	}
	after, _ := json.Marshal(w.value())
	if string(before) == string(after) {
		return cmd
	}
	if n.Bind != "" {
		set(a.state, n.Bind, w.value())
		a.seen[n.key] = string(after)
		delete(a.invalid, n.key)
	}
	return tui.Batch(cmd, a.dispatch(n.key, "change"))
}

func (a *App) find(key string) *Node {
	var found *Node
	var visit func(*Node)
	visit = func(n *Node) {
		if n.key == key {
			found = n
		}
		for _, c := range n.Children {
			visit(c)
		}
	}
	for _, n := range a.spec.Screens {
		visit(n)
	}
	return found
}

// valid checks the "required" fields on the current screen.
func (a *App) valid() bool {
	a.invalid = map[string]bool{}
	for _, n := range a.focusable() {
		if n.Required && !truthy(a.widgets[n.key].value()) {
			a.invalid[n.key] = true
		}
	}
	return len(a.invalid) == 0
}

func (a *App) dispatch(key, event string) tui.Cmd {
	n := a.find(key)
	if n == nil {
		return nil
	}
	if event == "select" && n.Bind != "" && n.Type == "menu" {
		set(a.state, n.Bind, a.widgets[key].value())
	}
	if event == "select" && n.Type == "datatable" {
		set(a.state, "selected", a.widgets[key].value())
	}
	quit := false
loop:
	for _, act := range n.On[event] {
		if act.If != "" && !eval(a.state, act.If) {
			continue
		}
		v := act.Value
		if s, ok := v.(string); ok {
			v = interpolate(a.state, s)
		}
		switch {
		case act.Set != "":
			set(a.state, act.Set, v)
		case act.Toggle != "":
			set(a.state, act.Toggle, !truthy(get(a.state, act.Toggle)))
		case act.Add != "":
			by := 1.0
			if v != nil {
				by = num(v)
			}
			set(a.state, act.Add, num(get(a.state, act.Add))+by)
		case act.Append != "":
			if truthy(v) {
				old, _ := get(a.state, act.Append).([]any)
				set(a.state, act.Append, append(slices.Clone(old), v))
			}
		case act.Clear != "":
			var zero any
			switch get(a.state, act.Clear).(type) {
			case string:
				zero = ""
			case []any:
				zero = []any{}
			case bool:
				zero = false
			case float64:
				zero = 0.0
			}
			set(a.state, act.Clear, zero)
			// nil is not loaded by sync, so clear bound widgets here.
			for k, w := range a.widgets {
				if m := a.find(k); m.Bind == act.Clear {
					w.load(zero)
				}
			}
		case act.Goto != "":
			a.screen = act.Goto
		case act.Notify != "":
			a.notice = interpolate(a.state, act.Notify)
		case act.Validate:
			if !a.valid() {
				a.notice = "Fill in the required fields."
				break loop
			}
		case act.Quit:
			quit = true
		}
	}
	a.sync()
	a.fixFocus()
	if quit {
		return tui.Quit()
	}
	return nil
}

func (a *App) stack(nodes []*Node, width int) string {
	var out []string
	for _, c := range nodes {
		if s := a.render(c, width); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "\n")
}

func (a *App) render(n *Node, width int) string {
	if n.Visible != "" && !eval(a.state, n.Visible) {
		return ""
	}
	c := components[n.Type]
	if c.draw != nil {
		return c.draw(a, n, width)
	}
	focused := n.key == a.focus
	body := a.widgets[n.key].view(width, focused)
	disabled := n.Disabled != "" && eval(a.state, n.Disabled)

	head := ""
	mark := "  "
	if focused {
		mark = marker
	}
	// Buttons and switches draw their own label.
	ownLabel := n.Type == "button" || n.Type == "checkbox" || n.Type == "toggle"
	if ownLabel {
		body = mark + strings.ReplaceAll(body, "\n", "\n  ")
	} else {
		label := ansi.Sanitize(n.Label)
		if n.Required {
			label += " *"
		}
		head = mark + label + "\n"
		body = "  " + strings.ReplaceAll(body, "\n", "\n  ")
	}
	if disabled {
		body += " (disabled)"
	}
	if a.invalid[n.key] {
		body += "\n  ! required"
	}
	if n.Type == "tabs" {
		return head + body + "\n" + a.render(n.Children[a.tab(n)], width)
	}
	return head + body
}

func (a *App) View() string {
	var lines []string
	if a.spec.Title != "" {
		lines = append(lines, ansi.Sanitize(a.spec.Title), "")
	}
	lines = append(lines, strings.Split(a.render(a.spec.Screens[a.screen], max(a.width-1, 20)), "\n")...)
	footer := "tab: next · shift+tab: back · esc: quit"
	if a.notice != "" {
		footer = fmt.Sprintf("%s  |  %s", ansi.Sanitize(a.notice), footer)
	}
	// Keep the focused component on screen when the page is taller than it.
	if room := a.height - 2; len(lines) > room && room > 0 {
		at := max(slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, marker) }), 0)
		start := min(max(at-room/2, 0), len(lines)-room)
		lines = lines[start : start+room]
	}
	return strings.Join(lines, "\n") + "\n\n" + footer
}
