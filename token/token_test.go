package token

import "testing"

// TestPositionString checks formatting with and without a source filename.
func TestPositionString(t *testing.T) {
	for _, tc := range []struct {
		position Position
		want     string
	}{
		{Position{File: "example.monkey", Line: 12, Column: 4}, "example.monkey:12:4"},
		{Position{Line: 2, Column: 17}, "2:17"},
	} {
		if got := tc.position.String(); got != tc.want {
			t.Errorf("Position.String() = %q; want %q", got, tc.want)
		}
	}
}

// TestLookupIdent checks reserved words and case-sensitive identifier lookup.
func TestLookupIdent(t *testing.T) {
	for literal, want := range map[string]Type{
		"fn": FUNCTION, "true": TRUE, "false": FALSE, "null": NULL,
		"if": IF, "else": ELSE, "return": RETURN, "try": TRY,
		"catch": CATCH, "finally": FINALLY, "throw": THROW, "del": DEL,
		"True": IDENT, "thrower": IDENT, "error": IDENT, "name": IDENT,
	} {
		if got := LookupIdent(literal); got != want {
			t.Errorf("LookupIdent(%q) = %q; want %q", literal, got, want)
		}
	}
}
