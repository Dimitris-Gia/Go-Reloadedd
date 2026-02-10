// Package reloaded provides small text-transformation helpers used by the
// reloader CLI. The helpers perform operations like hex/bin conversion,
// case modifiers, article fixing, quote spacing, and punctuation spacing.
package reloaded

// ProcessText runs the full sequence of transformations over the input
// string `s` and returns the transformed text. The order of operations is
// hex/bin conversion, case modifiers, article adjustment, quote handling,
// and punctuation normalization.
func ProcessText(s string) string {
	s = ProcessHexBin(s)
	s = ProcessCaseModifiers(s)
	s = ProcessArticles(s)
	s = ProcessPunctuation(s)
	s = ProcessQuotes(s)
	return s
}
