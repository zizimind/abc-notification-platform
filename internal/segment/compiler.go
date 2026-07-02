package segment

import (
	"encoding/json"
	"fmt"
	"strings"
)

// node is the untyped shape of a segment predicate. Exactly one of the fields
// (And, Or, or a leaf) is populated at each level.
type node struct {
	And   []json.RawMessage `json:"and"`
	Or    []json.RawMessage `json:"or"`
	Field string            `json:"field"`
	Op    string            `json:"op"`
	Value json.RawMessage   `json:"value"`
}

// Compile turns a segment predicate into a parameterized WHERE-body fragment.
// Values are returned as args and never inlined, so hostile input cannot alter
// the SQL structure. Nesting is unbounded.
func Compile(raw json.RawMessage, r Registry) (string, []any, error) {
	var n node
	if err := json.Unmarshal(raw, &n); err != nil {
		return "", nil, fmt.Errorf("segment: invalid json: %w", err)
	}
	switch {
	case len(n.And) > 0:
		return combine("AND", n.And, r)
	case len(n.Or) > 0:
		return combine("OR", n.Or, r)
	case n.Field != "":
		return leaf(n, r)
	default:
		return "", nil, fmt.Errorf("segment: node is neither a combinator nor a leaf: %s", raw)
	}
}

func combine(sep string, parts []json.RawMessage, r Registry) (string, []any, error) {
	if len(parts) == 0 {
		return "", nil, fmt.Errorf("segment: empty %s list", sep)
	}
	frags := make([]string, 0, len(parts))
	args := make([]any, 0, len(parts))
	for _, p := range parts {
		sql, a, err := Compile(p, r)
		if err != nil {
			return "", nil, err
		}
		frags = append(frags, sql)
		args = append(args, a...)
	}
	if len(frags) == 1 {
		return frags[0], args, nil
	}
	return "(" + strings.Join(frags, " "+sep+" ") + ")", args, nil
}

func leaf(n node, r Registry) (string, []any, error) {
	f, ok := r.Lookup(n.Field)
	if !ok {
		return "", nil, fmt.Errorf("segment: unknown field %q", n.Field)
	}
	if _, ok := f.Ops[n.Op]; !ok {
		return "", nil, fmt.Errorf("segment: op %q not allowed on field %q", n.Op, n.Field)
	}
	switch n.Op {
	case "has":
		var v string
		if err := json.Unmarshal(n.Value, &v); err != nil {
			return "", nil, fmt.Errorf("segment: %q expects a string: %w", n.Field, err)
		}
		return fmt.Sprintf("has(%s, ?)", f.Column), []any{v}, nil
	case "in":
		var vs []string
		if err := json.Unmarshal(n.Value, &vs); err != nil || len(vs) == 0 {
			return "", nil, fmt.Errorf("segment: %q with 'in' expects a non-empty list", n.Field)
		}
		// clickhouse-go expands a single slice arg for `IN (?)`. Pass the slice as
		// ONE arg — flattening into N scalars would break the single placeholder.
		return fmt.Sprintf("%s IN (?)", f.Column), []any{vs}, nil
	default: // =, >=, >, <, <=
		var v any
		if err := json.Unmarshal(n.Value, &v); err != nil {
			return "", nil, fmt.Errorf("segment: %q invalid value: %w", n.Field, err)
		}
		return fmt.Sprintf("%s %s ?", f.Column, n.Op), []any{v}, nil
	}
}
