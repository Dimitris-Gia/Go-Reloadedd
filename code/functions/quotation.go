package reloaded

// ProcessQuotes normalizes spacing around single-quote characters used as
// quote delimiters. It ensures there is a space before an opening quote when
// appropriate and removes extraneous spaces directly inside quotes. The
// function preserves content inside quotes but trims unwanted spaces at the
// quote boundaries.
func ProcessQuotes(s string) string {
	var newStr []rune
	inQuote := false

	for i := 0; i < len(s); i++ {
		char := rune(s[i])

		if char == '\'' {
			if !inQuote {
				// Άνοιγμα quote: βάζουμε space πριν αν χρειάζεται
				if len(newStr) > 0 && newStr[len(newStr)-1] != ' ' {
					newStr = append(newStr, ' ')
				}
			} else {
				// Κλείσιμο quote: αφαιρούμε space πριν αν υπάρχει
				if len(newStr) > 0 && newStr[len(newStr)-1] == ' ' {
					newStr = newStr[:len(newStr)-1]
				}
				if i+1 < len(s) && s[i+1] != ' ' && !IsPunctuation(rune(s[i+1])) {
					// Αν μετά το quote δεν υπάρχει space, προσθέτουμε
					newStr = append(newStr, char)
					newStr = append(newStr, ' ')
					inQuote = !inQuote
					continue
				}

			}

			newStr = append(newStr, char)
			inQuote = !inQuote
			continue
		}

		// Αν είμαστε μέσα σε quote
		if inQuote {
			// αγνοούμε space αμέσως μετά άνοιγμα quote
			if len(newStr) > 0 && newStr[len(newStr)-1] == '\'' && char == ' ' {
				continue
			}
			// αγνοούμε space πριν κλείσιμο quote
			if i+1 < len(s) && s[i+1] == '\'' && char == ' ' {
				continue
			}
		}

		newStr = append(newStr, char)
	}

	return string(newStr)
}
