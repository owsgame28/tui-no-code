package main

import (
	"strings"
	"testing"
	"time"

	"github.com/ows4444/tui/tuitest"
)

func TestDisabledMarkFollowsCondition(t *testing.T) {
	a := app(t, "examples/dashboard.json")
	if strings.Contains(a.View(), "(disabled)") {
		t.Fatalf("enabled button marked disabled:\n%s", a.View())
	}
	set(a.state, "used", 100.0)
	if !strings.Contains(a.View(), "(disabled)") {
		t.Fatalf("disabled button not marked:\n%s", a.View())
	}
}

// Runs the app in a real tui.Program against a virtual terminal.
func TestInRealProgram(t *testing.T) {
	s := tuitest.New(app(t, "examples/signup.json"), 80, 40)
	defer s.Close()
	s.Keys("A", "d", "a", "tab", "x", "tab", "tab", "tab", "space", "tab", "enter")
	if !s.WaitForText("Account for Ada", 2*time.Second) {
		t.Fatalf("screen:\n%s", strings.Join(s.Screen(), "\n"))
	}
}
