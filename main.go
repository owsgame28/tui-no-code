// Command nocode renders a terminal application described by a JSON file.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ows4444/tui"
	"github.com/ows4444/tui/ansi"
)

const usage = `usage:
  nocode run app.json        run the app; prints the final state as JSON
  nocode validate app.json   check the file
  nocode render app.json     print the first screen without a terminal
  nocode components          list component types`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, ansi.Sanitize(err.Error()))
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && args[0] == "components" {
		names := make([]string, 0, len(components))
		for n := range components {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			c := components[n]
			events := ""
			if len(c.events) > 0 {
				events = " [on: " + strings.Join(c.events, ", ") + "]"
			}
			fmt.Printf("%-12s %s%s\n", n, c.doc, events)
		}
		return nil
	}
	if len(args) != 2 {
		return errors.New(usage)
	}
	data, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	spec, err := Load(data)
	if err != nil {
		return err
	}
	switch args[0] {
	case "validate":
		fmt.Println("ok")
	case "render":
		fmt.Println(ansi.StripANSI(New(spec).View()))
	case "run":
		app := New(spec)
		// The UI goes to stderr so that stdout carries only the state.
		if _, err := tui.NewProgram(app, tui.WithOutput(os.Stderr), tui.WithAltScreen(true)).Run(); err != nil {
			return err
		}
		e := json.NewEncoder(os.Stdout)
		e.SetIndent("", "  ")
		return e.Encode(app.State())
	default:
		return errors.New(usage)
	}
	return nil
}
