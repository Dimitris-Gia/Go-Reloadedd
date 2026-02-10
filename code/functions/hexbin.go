package reloaded

import (
	"strconv"
	"strings"
)

// ProcessHexBin scans space-separated tokens and when it finds the marker
// `(hex)` or `(bin)` converts the previous token from hexadecimal or binary
// respectively into a decimal string. The marker token is removed from the
// output.
func ProcessHexBin(s string) string {
	words := strings.Fields(s)

	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			if n, err := strconv.ParseInt(words[i-1], 16, 64); err == nil {
				words[i-1] = strconv.Itoa(int(n))
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}

		if words[i] == "(bin)" && i > 0 {
			if n, err := strconv.ParseInt(words[i-1], 2, 64); err == nil {
				words[i-1] = strconv.Itoa(int(n))
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}
