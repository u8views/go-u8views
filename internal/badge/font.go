package badge

import (
	"regexp"
	"strings"
)

const DefaultFontFamily = "DejaVu Sans,Verdana,Geneva,sans-serif"

const maxFontNameLength = 64

var validFontName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 -]*$`)

// FontFamily returns a safe SVG font-family attribute value with the requested
// font prepended to DefaultFontFamily. Empty or invalid values fall back to
// DefaultFontFamily.
func FontFamily(font string) string {
	font = strings.TrimSpace(font)
	if font == "" || len(font) > maxFontNameLength || !validFontName.MatchString(font) {
		return DefaultFontFamily
	}

	return font + "," + DefaultFontFamily
}
