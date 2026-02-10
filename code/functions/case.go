package reloaded

import (
	"strconv"
	"strings"
	"unicode"
)

// ProcessCaseModifiers applies case-changing directives embedded in the
// token stream. Directives are expressed as parenthesized tokens such as
// `(up)`, `(low)`, and `(cap)`, or with an argument `(up,N)` to affect N
// preceding tokens. The function returns the text with the modifiers applied
// and the directive tokens removed.
func ProcessCaseModifiers(s string) string {
	newStr := strings.Fields(s)
	// modify up

	for i := 0; i < len(newStr); i++ {

		if newStr[i] == "(up)" && i > 0 {
			newStr[i-1] = strings.ToUpper(newStr[i-1])
			newStr = append(newStr[:i], newStr[i+1:]...)
			i--
		}

		if newStr[i] == "(up," && i > 0 {
			num, found := strings.CutSuffix(newStr[i+1], ")")
			if found {
				n, _ := strconv.Atoi(num)
				if n > i {
					n = i
				}
				for j := i - n; j < i; j++ {
					newStr[j] = strings.ToUpper(newStr[j])
				}
			}
			newStr = append(newStr[:i], newStr[i+2:]...)
			i--
		}

		for i := 0; i < len(newStr); i++ {
			if newStr[i] == "(low)" && i > 0 {
				newStr[i-1] = strings.ToLower(newStr[i-1])
				newStr = append(newStr[:i], newStr[i+1:]...)
				i--
			}
		}

		if newStr[i] == "(low," && i > 0 {
			num, found := strings.CutSuffix(newStr[i+1], ")")
			if found {
				n, _ := strconv.Atoi(num)
				if n > i {
					n = i
				}
				for j := i - n; j < i; j++ {
					newStr[j] = strings.ToLower(newStr[j])
				}
			}
			newStr = append(newStr[:i], newStr[i+2:]...)
			i--
		}

		if newStr[i] == "(cap)" && i > 0 {
			temp := []rune(strings.ToLower(newStr[i-1]))
			temp[0] = unicode.ToUpper(temp[0])
			newStr[i-1] = string(temp)
			newStr = append(newStr[:i], newStr[i+1:]...)
			i--
		}

		if newStr[i] == "(cap," && i > 0 {
			num, found := strings.CutSuffix(newStr[i+1], ")")
			if found {
				n, _ := strconv.Atoi(num)
				if n > i {
					n = i
				}
				for j := i - n; j < i; j++ {
					word := strings.ToLower(newStr[j])
					temp := []rune(word)
					temp[0] = unicode.ToUpper(temp[0])
					newStr[j] = string(temp)
				}
			}
			newStr = append(newStr[:i], newStr[i+2:]...)
			i--
		}
	}
	return strings.Join(newStr, " ")
}
