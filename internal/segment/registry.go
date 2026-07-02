// Package segment compiles structured audience predicates into parameterized
// ClickHouse SQL. Only fields and operators present in the registry are allowed,
// and values are always bound as parameters — the compiler never interpolates
// user input into SQL text.
package segment

// ValueKind constrains how a field's value is validated and bound.
type ValueKind int

const (
	KindString ValueKind = iota
	KindStringSlice
	KindNumber
)

// Field describes one queryable column and the operators legal against it.
type Field struct {
	Column string
	Ops    map[string]struct{}
	Kind   ValueKind
}

// Registry is the whitelist of queryable fields.
type Registry struct {
	fields map[string]Field
}

// Lookup returns the field definition and whether it is registered.
func (r Registry) Lookup(name string) (Field, bool) {
	f, ok := r.fields[name]
	return f, ok
}

func ops(names ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(names))
	for _, n := range names {
		m[n] = struct{}{}
	}
	return m
}

// DefaultRegistry is the field set backing the audience segment builder. It maps
// each product-facing field to its ClickHouse column in the users_attr table.
func DefaultRegistry() Registry {
	return Registry{fields: map[string]Field{
		"product":     {Column: "products", Ops: ops("has"), Kind: KindString},
		"country":     {Column: "country", Ops: ops("in", "="), Kind: KindStringSlice},
		"app_version": {Column: "app_version", Ops: ops(">=", ">", "="), Kind: KindString},
		// last_active_days maps to a computed expression: there is no such column,
		// only last_active_at. The Column value is trusted SQL text (never user
		// input), so a derived expression here is injection-safe.
		"last_active_days": {Column: "dateDiff('day', last_active_at, now())", Ops: ops("<", "<="), Kind: KindNumber},
		"engagement":       {Column: "engagement", Ops: ops(">", ">="), Kind: KindNumber},
	}}
}
