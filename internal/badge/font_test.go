package badge

import (
	"strings"
	"testing"
)

func TestFontFamily(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty uses default",
			in:   "",
			want: DefaultFontFamily,
		},
		{
			name: "whitespace uses default",
			in:   "   ",
			want: DefaultFontFamily,
		},
		{
			name: "valid font prepends to default",
			in:   "Mona Sans",
			want: "Mona Sans," + DefaultFontFamily,
		},
		{
			name: "trims surrounding whitespace",
			in:   "  Fira Code  ",
			want: "Fira Code," + DefaultFontFamily,
		},
		{
			name: "rejects quotes and svg injection",
			in:   `Mona Sans"><script>alert(1)</script>`,
			want: DefaultFontFamily,
		},
		{
			name: "rejects single quotes",
			in:   `'Mona Sans'`,
			want: DefaultFontFamily,
		},
		{
			name: "rejects comma-separated list",
			in:   "Mona Sans,Arial",
			want: DefaultFontFamily,
		},
		{
			name: "rejects overly long font name",
			in:   strings.Repeat("a", maxFontNameLength+1),
			want: DefaultFontFamily,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FontFamily(tc.in); got != tc.want {
				t.Fatalf("FontFamily(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
