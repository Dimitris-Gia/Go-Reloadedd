package reloaded

// ProcessArticles adjusts indefinite articles in English-like text. When an
// article "a" or "A" appears before a word that begins with a vowel (or
// an 'h' in this heuristic), this function inserts an "n" to produce
// "an". It preserves spacing and other characters.
func ProcessArticles(s string) string {
	var newStr []rune

	for i := 0; i < len(s); i++ {
		char := rune(s[i])
		if i+2 < len(s) && string(s[i+1]) == " " && articles(rune(s[i+2])) {
			if char == 'a' || char == 'A' {
				if len(newStr) > 0 && newStr[len(newStr)-1] == ' ' {
					newStr = append(newStr, char)
					newStr = append(newStr, 'n')
					continue
				}
			}

		}
		newStr = append(newStr, char)
	}
	return string(newStr)
}

// articles reports whether the rune is treated as starting with a vowel (or
// 'h') for the simple article rule used by ProcessArticles.
func articles(char rune) bool {
	art := []rune{'h', 'a', 'e', 'i', 'o', 'u'}

	for i := 0; i < len(art); i++ {
		if char == art[i] {
			return true
		}

	}
	return false
}
