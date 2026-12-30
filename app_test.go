package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ows4444/tui"
)

func app(t *testing.T, file string) *App {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}
	a := New(s)
	a.Update(tui.ResizeMsg{Width: 80, Height: 60})
	return a
}

// send delivers a key and runs the Cmd it returns, as the Program would.
func send(a *App, k tui.Key) {
	_, cmd := a.Update(k)
	if cmd != nil {
		if m, ok := cmd().(fired); ok {
			a.Update(m)
		}
	}
}

func typ(a *App, s string) {
	for _, r := range s {
		send(a, tui.Key{Type: tui.KeyRunes, Text: string(r)})
	}
}

var (
	tab   = tui.Key{Type: tui.KeyTab}
	enter = tui.Key{Type: tui.KeyEnter}
	space = tui.Key{Type: tui.KeySpace, Text: " "}
)

func TestExamplesRender(t *testing.T) {
	files, _ := filepath.Glob("examples/*.json")
	if len(files) == 0 {
		t.Fatal("no examples")
	}
	for _, f := range files {
		if app(t, f).View() == "" {
			t.Errorf("%s: empty view", f)
		}
	}
}

func TestEveryComponentRenders(t *testing.T) {
	for name := range components {
		spec := `{"view":{"type":"` + name + `","options":["a"],"columns":["c"],"text":"x","label":"l"`
		if name == "tabs" {
			spec += `,"children":[{"type":"spacer"}]`
		}
		s, err := Load([]byte(spec + "}}"))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		a := New(s)
		a.View()
		for _, k := range []tui.Key{space, enter, {Type: tui.KeyDown}, {Type: tui.KeyRight}} {
			send(a, k)
			a.View()
		}
	}
}

func TestSignupFlow(t *testing.T) {
	a := app(t, "examples/signup.json")
	typ(a, "Ada")
	send(a, tab)
	typ(a, "s3cret")
	for i := 0; i < 3; i++ { // radio, multiselect, checkbox (slider hidden)
		send(a, tab)
	}
	send(a, space)
	send(a, tab) // button, now enabled
	send(a, enter)
	if a.screen != "done" || !strings.Contains(a.View(), "Account for Ada on the Community plan") {
		t.Fatalf("screen %q:\n%s", a.screen, a.View())
	}
	if got := a.State()["password"]; got != "[redacted]" {
		t.Errorf("password = %v", got)
	}
}

func TestRequiredBlocks(t *testing.T) {
	a := app(t, "examples/signup.json")
	set(a.state, "agree", true)
	a.sync()
	a.focus = "form.6"
	send(a, enter)
	if a.screen != "form" || !strings.Contains(a.View(), "! required") {
		t.Fatalf("validation did not block:\n%s", a.View())
	}
}

func TestAppendAndClear(t *testing.T) {
	a := app(t, "examples/dashboard.json")
	send(a, tui.Key{Type: tui.KeyRight}) // second tab
	send(a, tab)                         // table
	send(a, tab)                         // input
	typ(a, "initech")
	send(a, tab)
	send(a, enter)
	v := a.View()
	if !strings.Contains(v, "initech") || a.state["draft"] != "" {
		t.Fatalf("draft=%q\n%s", a.state["draft"], v)
	}
	if n := len(a.state["tenants"].([]any)); n != 3 {
		t.Fatalf("%d tenants", n)
	}
}

func TestBadSpecs(t *testing.T) {
	for _, bad := range []string{
		`{}`,
		`{"view":{"type":"nope"}}`,
		`{"view":{"type":"text","txt":"typo"}}`,
		`{"view":{"type":"select"}}`,
		`{"view":{"type":"button","on":{"press":[{"goto":"missing"}]}}}`,
		`{"view":{"type":"column","children":[null]}}`,
	} {
		if _, err := Load([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
