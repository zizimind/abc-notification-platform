package segment

import (
	"encoding/json"
	"testing"
)

func TestCompile(t *testing.T) {
	t.Parallel()
	r := DefaultRegistry()
	tests := []struct {
		name    string
		in      string
		wantSQL string
		wantErr bool
	}{
		{
			name:    "single leaf",
			in:      `{"field":"product","op":"has","value":"iview"}`,
			wantSQL: "has(products, ?)",
		},
		{
			name:    "nested and/or",
			in:      `{"and":[{"field":"product","op":"has","value":"iview"},{"or":[{"field":"country","op":"in","value":["AU","NZ"]},{"field":"app_version","op":">=","value":"4.2"}]}]}`,
			wantSQL: "(has(products, ?) AND (country IN (?) OR app_version >= ?))",
		},
		{name: "unknown field", in: `{"field":"password","op":"=","value":"x"}`, wantErr: true},
		{name: "illegal op", in: `{"field":"country","op":"like","value":"A%"}`, wantErr: true},
		{name: "injection in value is not interpolated", in: `{"field":"app_version","op":"=","value":"4.2'); DROP TABLE users_attr;--"}`, wantSQL: "app_version = ?"},
		{name: "last_active_days maps to computed expr", in: `{"field":"last_active_days","op":"<","value":30}`, wantSQL: "dateDiff('day', last_active_at, now()) < ?"},
		{name: "empty object", in: `{}`, wantErr: true},
		{name: "empty and list", in: `{"and":[]}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sql, args, err := Compile(json.RawMessage(tc.in), r)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got sql=%q args=%v", sql, args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if sql != tc.wantSQL {
				t.Fatalf("sql = %q, want %q", sql, tc.wantSQL)
			}
		})
	}
}
