package segment

import "testing"

func TestDefaultRegistryKnownAndUnknown(t *testing.T) {
	t.Parallel()
	r := DefaultRegistry()

	f, ok := r.Lookup("country")
	if !ok {
		t.Fatal("country must be a known field")
	}
	if f.Column != "country" {
		t.Fatalf("country column = %q, want country", f.Column)
	}
	if _, ok := f.Ops["in"]; !ok {
		t.Fatal("country must allow the 'in' op")
	}
	if _, ok := r.Lookup("password"); ok {
		t.Fatal("password must NOT be a known field (whitelist)")
	}
}
