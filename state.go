package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func get(state map[string]any, path string) any {
	var v any = state
	for _, p := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}

func set(state map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		m, ok := state[p].(map[string]any)
		if !ok {
			m = map[string]any{}
			state[p] = m
		}
		state = m
	}
	state[parts[len(parts)-1]] = v
}

func str(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		s := make([]string, len(v))
		for i := range v {
			s[i] = str(v[i])
		}
		return strings.Join(s, ", ")
	case map[string]any:
		b, _ := json.Marshal(v)
		return string(b)
	}
	return fmt.Sprint(v)
}

func num(v any) float64 {
	f, _ := strconv.ParseFloat(str(v), 64)
	return f
}

func truthy(v any) bool {
	switch v := v.(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case float64:
		return v != 0
	case []any:
		return len(v) > 0
	}
	return true
}

var placeholder = regexp.MustCompile(`\{\{\s*([\w.]+)\s*\}\}`)

// interpolate replaces {{path}} with the state value at path.
func interpolate(state map[string]any, s string) string {
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		return str(get(state, placeholder.FindStringSubmatch(m)[1]))
	})
}

// eval evaluates a condition: "path", "!path", "path == value", "!=", ">",
// "<", joined by "&&". It runs no code.
func eval(state map[string]any, cond string) bool {
	for _, term := range strings.Split(cond, "&&") {
		if !term1(state, strings.TrimSpace(term)) {
			return false
		}
	}
	return true
}

func term1(state map[string]any, t string) bool {
	for _, op := range []string{"==", "!=", ">", "<"} {
		l, r, ok := strings.Cut(t, op)
		if !ok {
			continue
		}
		left := get(state, strings.TrimSpace(l))
		right := strings.Trim(strings.TrimSpace(r), `"'`)
		switch op {
		case "==":
			return str(left) == right
		case "!=":
			return str(left) != right
		case ">":
			return num(left) > num(right)
		default:
			return num(left) < num(right)
		}
	}
	if rest, ok := strings.CutPrefix(t, "!"); ok {
		return !truthy(get(state, rest))
	}
	return truthy(get(state, t))
}
