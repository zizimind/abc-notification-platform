package seeder

import "testing"

func TestGenerateUserDeterministic(t *testing.T) {
	a := GenerateUser(123, []string{"AU", "NZ"}, []string{"iview", "news", "sport"})
	b := GenerateUser(123, []string{"AU", "NZ"}, []string{"iview", "news", "sport"})
	if a.Country != b.Country || len(a.Products) != len(b.Products) {
		t.Fatal("same index must produce same user")
	}
	if a.Country != "AU" && a.Country != "NZ" {
		t.Fatalf("country must come from the pool, got %q", a.Country)
	}
	if len(a.Products) == 0 {
		t.Fatal("user should subscribe to at least one product")
	}
}
