package main

import (
	"math"
	"slices"
	"strings"

	"github.com/ows4444/tui"
	"github.com/ows4444/tui/ansi"
	"github.com/ows4444/tui/button"
	"github.com/ows4444/tui/checkbox"
	"github.com/ows4444/tui/datatable"
	"github.com/ows4444/tui/dropdown"
	"github.com/ows4444/tui/layout"
	"github.com/ows4444/tui/markdown"
	"github.com/ows4444/tui/multiselect"
	"github.com/ows4444/tui/numberinput"
	"github.com/ows4444/tui/passwordinput"
	"github.com/ows4444/tui/picker"
	"github.com/ows4444/tui/radiogroup"
	"github.com/ows4444/tui/rating"
	"github.com/ows4444/tui/slider"
	"github.com/ows4444/tui/tabs"
	"github.com/ows4444/tui/textarea"
	"github.com/ows4444/tui/textinput"
	"github.com/ows4444/tui/theme"
	"github.com/ows4444/tui/toggle"
	"github.com/ows4444/tui/widgets"
)

// widget adapts one stateful tui component to the runtime.
type widget interface {
	update(tui.Msg) tui.Cmd
	view(width int, focused bool) string
	value() any // the value to store in state
	load(v any) // show a value that came from state
}

type component struct {
	doc          string
	events       []string
	needsOptions bool
	// Set for stateful components.
	make func(*Node, theme.Theme) widget
	// Set for display components.
	draw func(a *App, n *Node, width int) string
}

var components map[string]component

// ctl implements widget with closures, so each component is a few lines.
type ctl struct {
	u func(tui.Msg) tui.Cmd
	v func(int, bool) string
	g func() any
	l func(any)
}

func (c ctl) update(m tui.Msg) tui.Cmd  { return c.u(m) }
func (c ctl) view(w int, f bool) string { return c.v(w, f) }
func (c ctl) value() any {
	if c.g == nil {
		return nil
	}
	return c.g()
}
func (c ctl) load(v any) {
	if c.l != nil {
		c.l(v)
	}
}

type focusable interface {
	Focus() tui.Cmd
	Blur()
}

func focusTo(f focusable, on bool) {
	if on {
		f.Focus()
	} else {
		f.Blur()
	}
}

func text(m *textinput.Model, width int) { m.Width = max(width-4, 8) }

func list(v any) []string {
	a, _ := v.([]any)
	s := make([]string, len(a))
	for i := range a {
		s[i] = str(a[i])
	}
	return s
}

func rows(a *App, n *Node) [][]string {
	if n.Bind == "" {
		return n.Rows
	}
	src, _ := get(a.state, n.Bind).([]any)
	out := make([][]string, len(src))
	for i, r := range src {
		row := make([]string, len(n.Columns))
		switch r := r.(type) {
		case map[string]any:
			for j, c := range n.Columns {
				row[j] = ansi.Sanitize(str(r[c]))
			}
		case []any:
			for j := range min(len(r), len(row)) {
				row[j] = ansi.Sanitize(str(r[j]))
			}
		default:
			if len(row) > 0 {
				row[0] = ansi.Sanitize(str(r))
			}
		}
		out[i] = row
	}
	return out
}

var badgeVariants = map[string]widgets.Variant{
	"": widgets.VariantInfo, "info": widgets.VariantInfo, "success": widgets.VariantSuccess,
	"warning": widgets.VariantWarning, "error": widgets.VariantError,
}

// shown is the sanitised, interpolated text of a display node.
func (a *App) shown(s string) string { return ansi.Sanitize(interpolate(a.state, s)) }

func init() {
	change := []string{"change"}
	components = map[string]component{
		// layout
		"column": {doc: "children stacked", draw: func(a *App, n *Node, w int) string { return a.stack(n.Children, w) }},
		"row": {doc: "children side by side", draw: func(a *App, n *Node, w int) string {
			var blocks []string
			each := (w - 2*max(len(n.Children)-1, 0)) / max(len(n.Children), 1)
			for _, c := range n.Children {
				if s := a.render(c, each); s != "" {
					if len(blocks) > 0 {
						blocks = append(blocks, "  ")
					}
					blocks = append(blocks, s)
				}
			}
			return layout.JoinHorizontalJustify(0, layout.JustifyStart, blocks...)
		}},
		"box": {doc: "bordered group with a label", draw: func(a *App, n *Node, w int) string {
			return widgets.Box(a.shown(n.Label), a.stack(n.Children, max(w-4, 10)), a.theme, w)
		}},
		"tabs": {doc: "one child per option", events: change, needsOptions: true, make: func(n *Node, t theme.Theme) widget {
			m := tabs.New(n.Options...).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(int, bool) string { return m.View() },
				g: func() any { return float64(m.Active()) },
				l: func(v any) { m.SetActive(int(num(v))) },
			}
		}},

		// display
		"heading": {doc: "bold title", draw: func(a *App, n *Node, w int) string {
			return widgets.Header(a.shown(n.Text), a.theme)
		}},
		"text": {doc: "wrapped text", draw: func(a *App, n *Node, w int) string { return ansi.Wrap(a.shown(n.Text), w) }},
		"markdown": {doc: "markdown text", draw: func(a *App, n *Node, w int) string {
			return markdown.Render(interpolate(a.state, n.Text), w, a.theme)
		}},
		"code": {doc: "code block", draw: func(a *App, n *Node, w int) string {
			return widgets.CodeBlock(a.shown(n.Text), w, true, a.theme)
		}},
		"divider": {doc: "horizontal rule", draw: func(a *App, n *Node, w int) string { return widgets.DividerWith(w, a.theme) }},
		"spacer":  {doc: "blank line", draw: func(*App, *Node, int) string { return " " }},
		"badge": {doc: "coloured label", draw: func(a *App, n *Node, w int) string {
			return widgets.Badge(a.shown(n.Text), badgeVariants[n.Variant], a.theme)
		}},
		"alert": {doc: "message by variant", draw: func(a *App, n *Node, w int) string {
			return widgets.Alert(a.shown(n.Text), badgeVariants[n.Variant], a.theme, w)
		}},
		"progress": {doc: "bar for bind between 0 and max", draw: func(a *App, n *Node, w int) string {
			top := n.Max
			if top == 0 {
				top = 100
			}
			// ProgressBar takes a fraction from 0 to 1.
			p := math.Max(0, math.Min(1, num(get(a.state, n.Bind))/top))
			return widgets.ProgressBar(p, max(w-10, 10), a.theme)
		}},
		"list": {doc: "bulleted options or bound array", draw: func(a *App, n *Node, w int) string {
			items := n.Options
			if n.Bind != "" {
				items = list(get(a.state, n.Bind))
			}
			return widgets.ListWith(ansi.CleanAll(false, items), widgets.MarkerBullet, a.theme)
		}},
		"table": {doc: "static table: columns + rows or bind", draw: func(a *App, n *Node, w int) string {
			return widgets.Table(n.Columns, rows(a, n), a.theme)
		}},

		// inputs
		"input": {doc: "one-line text", events: change, make: func(n *Node, t theme.Theme) widget {
			m := textinput.New().SetTheme(t)
			m.Placeholder = n.Placeholder
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(w int, f bool) string { focusTo(&m, f); text(&m, w); return m.View() },
				g: func() any { return m.Value() },
				l: func(v any) { m.SetValue(str(v)) },
			}
		}},
		"password": {doc: "masked text", events: change, make: func(n *Node, t theme.Theme) widget {
			m := passwordinput.New().SetTheme(t)
			m.Placeholder = n.Placeholder
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(w int, f bool) string { focusTo(&m.Model, f); text(&m.Model, w); return m.View() },
				g: func() any { return m.Value() },
				l: func(v any) { m.SetValue(str(v)) },
			}
		}},
		"number": {doc: "integer", events: change, make: func(n *Node, t theme.Theme) widget {
			m := numberinput.New().SetTheme(t)
			m.Placeholder = n.Placeholder
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(w int, f bool) string { focusTo(&m.Model, f); text(&m.Model, w); return m.View() },
				g: func() any {
					if m.Value() == "" || m.Value() == "-" {
						return nil
					}
					return num(m.Value())
				},
				l: func(v any) { m.SetValue(str(v)) },
			}
		}},
		"textarea": {doc: "multi-line text", events: change, make: func(n *Node, t theme.Theme) widget {
			m := textarea.New().SetTheme(t)
			m.Placeholder, m.Height, m.SoftWrap = n.Placeholder, 4, true
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(w int, f bool) string { focusTo(&m, f); m.Width = max(w-4, 8); return m.View() },
				g: func() any { return m.Value() },
				l: func(v any) { m.SetValue(str(v)) },
			}
		}},
		"checkbox": {doc: "true/false box", events: change, make: func(n *Node, t theme.Theme) widget {
			m := checkbox.New(n.Label).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string { focusTo(&m, f); return m.View() },
				g: func() any { return m.Checked() },
				l: func(v any) { m.SetChecked(truthy(v)) },
			}
		}},
		"toggle": {doc: "on/off switch", events: change, make: func(n *Node, t theme.Theme) widget {
			m := toggle.New(n.Label).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string { focusTo(&m, f); return m.View() },
				g: func() any { return m.On() },
				l: func(v any) { m.SetOn(truthy(v)) },
			}
		}},
		"radio": {doc: "choose one, all shown", events: change, needsOptions: true, make: func(n *Node, t theme.Theme) widget {
			m := radiogroup.New(n.Options...).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string { focusTo(&m, f); return m.View() },
				g: func() any { return m.Value() },
				l: func(v any) { m.SelectValue(str(v)) },
			}
		}},
		"select": {doc: "choose one from a dropdown", events: change, needsOptions: true, make: func(n *Node, t theme.Theme) widget {
			m := dropdown.New("", n.Options...).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string {
					focusTo(&m, f)
					if m.Open() {
						return m.View() + "\n" + m.Popup()
					}
					return m.View()
				},
				g: func() any {
					if m.Selected() < 0 {
						return nil
					}
					return m.Value()
				},
				l: func(v any) { m.SetSelected(slices.Index(n.Options, str(v))) },
			}
		}},
		"multiselect": {doc: "choose many", events: change, needsOptions: true, make: func(n *Node, t theme.Theme) widget {
			m := multiselect.NewStrings(n.Options...).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(int, bool) string { return strings.TrimRight(m.View(), "\n") },
				g: func() any {
					out := []any{}
					for _, i := range m.SelectedIndexes() {
						out = append(out, m.Items[i].Value)
					}
					return out
				},
				l: func(v any) {
					want := list(v)
					for i, it := range m.Items {
						if slices.Contains(want, it.Value) != m.IsSelected(i) {
							m.Toggle(i)
						}
					}
				},
			}
		}},
		"slider": {doc: "number in min..max", events: change, make: func(n *Node, t theme.Theme) widget {
			top := n.Max
			if top == 0 {
				top = 100
			}
			m := slider.New(n.Min, top).SetTheme(t)
			m.ShowValue = true
			if n.Step > 0 {
				m.Step = n.Step
			}
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(w int, f bool) string { focusTo(&m, f); m.Width = max(w-12, 8); return m.View() },
				g: func() any { return m.Value() },
				l: func(v any) { m.SetValue(num(v)) },
			}
		}},
		"rating": {doc: "stars up to max", events: change, make: func(n *Node, t theme.Theme) widget {
			top := int(n.Max)
			if top <= 0 {
				top = 5
			}
			m := rating.New(top).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string { focusTo(&m, f); return m.View() },
				g: func() any { return float64(m.Value()) },
				l: func(v any) { m.SetValue(int(num(v))) },
			}
		}},

		// actions
		"button": {doc: "runs on.press", events: []string{"press"}, make: func(n *Node, t theme.Theme) widget {
			m := button.New(n.Label).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(_ int, f bool) string { focusTo(&m, f); return m.View() },
			}
		}},
		"menu": {doc: "list of choices, runs on.select", events: []string{"select"}, needsOptions: true, make: func(n *Node, t theme.Theme) widget {
			m := picker.NewStrings(n.Options...).SetTheme(t)
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) { m, c = m.Update(msg); return },
				v: func(int, bool) string { return strings.TrimRight(m.View(), "\n") },
				g: func() any { return m.Highlighted().Value },
			}
		}},
		"datatable": {doc: "navigable, sortable table", events: []string{"select"}, make: func(n *Node, t theme.Theme) widget {
			m := datatable.New(n.Columns, n.Rows).SetTheme(t)
			m.Height = 8
			var picked any
			return ctl{
				u: func(msg tui.Msg) (c tui.Cmd) {
					m, c = m.Update(msg)
					if i := m.SourceRow(m.Cursor()); i >= 0 && i < len(m.Rows) {
						picked = strings.Join(m.Rows[i], ", ")
					}
					return
				},
				v: func(int, bool) string { return m.View() },
				g: func() any { return picked },
				l: func(v any) {
					if r, ok := v.([][]string); ok {
						m.SetRows(r)
					}
				},
			}
		}},
	}
}
