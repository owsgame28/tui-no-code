# nocode: terminal apps from JSON

Describe screens, state and behaviour in one JSON file. No Go code is needed.
Built on [`tui`](https://github.com/ows4444/tui) and the standard library only.

```console
$ go run . run examples/signup.json        # UI on stderr, final state on stdout
$ go run . validate examples/signup.json
$ go run . render examples/dashboard.json  # print the first screen
$ go run . components                      # list the component types
```

Keys: Tab and Shift+Tab move, Esc or Ctrl+C quits.

## File format

```json
{
  "title": "Demo",
  "theme": "",
  "state": {"name": "", "count": 0},
  "start": "home",
  "screens": {"home": {"type": "column", "children": []}}
}
```

Use `"view": {...}` instead of `start` and `screens` for a single screen.

Component fields: `type`, `label`, `text`, `bind`, `placeholder`, `options`,
`columns`, `rows`, `min`, `max`, `step`, `variant`, `required`, `visible`,
`disabled`, `on`, `children`. Unknown fields are rejected.

- **bind**: the state path the component reads and writes, such as `user.name`.
- **{{path}}**: inserts a state value into `text`, box labels, `notify` and action values.
- **visible / disabled**: `agree`, `!agree`, `plan == Premium`, `used > 99`, joined by `&&`.
- **on**: `change`, `press` (button) or `select` (menu, datatable). A datatable
  stores the chosen row in `selected`.

## Actions

Each action has one verb, plus an optional `if` condition.

| Verb | Effect |
|---|---|
| `{"set": "path", "value": v}` | set a value |
| `{"toggle": "path"}` | flip true/false |
| `{"add": "path", "value": n}` | add a number (default 1) |
| `{"append": "path", "value": v}` | add to a list |
| `{"clear": "path"}` | empty a value |
| `{"goto": "screen"}` | change screen |
| `{"notify": "text"}` | show a message in the footer |
| `{"validate": true}` | stop here if a `required` field is empty |
| `{"quit": true}` | exit |

A spec cannot run commands, read files or use the network. Password values are
redacted in the printed state.

## Not yet covered

Mouse, saving state to a file, data from HTTP or a database, and these
library components: dialog, drawer, menu bar, tree view, file picker, date
picker, charts, spinner, toast, split pane and window.

To add a component, add one entry to the map in `components.go`.
