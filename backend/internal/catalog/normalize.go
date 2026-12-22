package catalog

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Apostrophe-like characters people type for the Oromo hudhaa (glottal stop).
var apostrophes = strings.NewReplacer("’", "'", "‘", "'", "`", "'", "ʼ", "'", "´", "'", "′", "'", "ʻ", "'")

// Normalize gives the canonical stored form of a written word (D3):
// NFC, lower-case, one apostrophe style, single spaces.
func Normalize(s string) string {
	s = norm.NFC.String(s)
	s = strings.ToLower(apostrophes.Replace(s))
	return strings.Join(strings.Fields(s), " ")
}

// SearchKey gives a loose form for matching (D3): it also drops accents and
// apostrophes, and collapses doubled letters, so "bu'aa" and "bua" match and
// "beekaa" matches "beka". Only letters, digits and spaces remain, which also
// keeps LIKE wildcards out of queries.
func SearchKey(s string) string {
	decomposed := norm.NFD.String(Normalize(s))
	var b strings.Builder
	var prev rune
	for _, r := range decomposed {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if r == prev && unicode.IsLetter(r) {
				continue
			}
		case unicode.IsSpace(r):
			if prev == ' ' || b.Len() == 0 {
				continue
			}
			r = ' '
		default:
			continue
		}
		b.WriteRune(r)
		prev = r
	}
	return strings.TrimSpace(b.String())
}
