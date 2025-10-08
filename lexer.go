package dupher

import (
	"unicode"
)

type Token struct {
	Text string
	Line int
	Col  int
}

func Tokenize(source string) []Token {
	var tokens []Token
	runes := []rune(source)
	line := 1
	col := 1
	i := 0

	for i < len(runes) {
		for i < len(runes) && unicode.IsSpace(runes[i]) {
			if runes[i] == '\n' {
				line++
				col = 1
			} else {
				col++
			}
			i++
		}

		if i >= len(runes) {
			break
		}

		start := i
		startCol := col

		if runes[i] == '"' {
			i++
			col++
			for i < len(runes) && runes[i] != '"' {
				if runes[i] == '\\' && i+1 < len(runes) {
					i += 2
					col += 2
				} else {
					if runes[i] == '\n' {
						line++
						col = 1
					} else {
						col++
					}
					i++
				}
			}

			if i < len(runes) {
				i++
				col++
			}

			tokens = append(tokens, Token{string(runes[start:i]), line, startCol})

		} else if i+1 < len(runes) && ((runes[i] == '=' && runes[i+1] == '=') ||
			(runes[i] == '!' && runes[i+1] == '=') ||
			(runes[i] == '&' && runes[i+1] == '&') ||
			(runes[i] == '|' && runes[i+1] == '|') ||
			(runes[i] == ':' && runes[i+1] == '=') ||
			(runes[i] == '<' && runes[i+1] == '-')) {
			i += 2
			col += 2
			tokens = append(tokens, Token{string(runes[start:i]), line, startCol})

		} else if unicode.IsLetter(runes[i]) || runes[i] == '_' {
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
				col++
			}

			tokens = append(tokens, Token{string(runes[start:i]), line, startCol})

		} else if unicode.IsDigit(runes[i]) {
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
				col++
			}

			if i < len(runes) && runes[i] == '.' && i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				i++
				col++
				for i < len(runes) && unicode.IsDigit(runes[i]) {
					i++
					col++
				}
			}

			tokens = append(tokens, Token{string(runes[start:i]), line, startCol})

		} else {
			i++
			col++
			tokens = append(tokens, Token{string(runes[start:i]), line, startCol})
		}
	}

	return tokens
}
