package reloaded

// ProcessPunctuation normalizes spacing around punctuation. It ensures there is
// no space before punctuation marks and exactly one space after them when the
// following character is not another punctuation mark.
func ProcessPunctuation(s string) string {
	var newStr []rune

	for i := 0; i < len(s); i++ {
		char := rune(s[i])
		if IsPunctuation(char) {
			if len(newStr) > 0 && newStr[len(newStr)-1] == ' ' {
				newStr = newStr[:len(newStr)-1]
			}
			newStr = append(newStr, char)

			if i+1 < len(s) && !IsPunctuation(rune(s[i+1])) && s[i+1] != ' ' {
				newStr = append(newStr, ' ')
			}
		} else {
			newStr = append(newStr, char)
		}
	}
	return string(newStr)
}

// IsPunctuation reports whether `char` is one of the punctuation characters
// handled by ProcessPunctuation.
func IsPunctuation(char rune) bool {
	punctuation := []rune{'!', '.', ',', '?', ':', ';'}
	for i := 0; i < len(punctuation); i++ {
		if char == punctuation[i] {
			return true
		}
	}
	return false
}
