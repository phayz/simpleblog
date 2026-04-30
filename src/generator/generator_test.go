package generator

import "testing"

func TestSlugify(t *testing.T) {
	if got, want := slugify("Static Site Generators"), "static-site-generators"; got != want {
		t.Fatalf("slugify() = %q, want %q", got, want)
	}
}
