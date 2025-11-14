package py

import (
	"unicode"
)

func Tokenize(source string) []Token {
	var tokens []Token

	runes := []rune(source)
	i := 0
	line := 1
	col := 1
	indentStack := []int{0}

	for i < len(runes) {
		lineStart := col == 1

		if lineStart && i < len(runes) {
			var indent int
			i, col, indent = countIndent(runes, i, col)

			if i >= len(runes) || runes[i] == '\n' {
				if i < len(runes) {
					i++
					line++
					col = 1
				}
				continue
			}

			currentIndent := indentStack[len(indentStack)-1]
			if indent > currentIndent {
				tokens = append(tokens, Token{INDENT, "", line, 1})
				indentStack = append(indentStack, indent)
			} else if indent < currentIndent {
				for len(indentStack) > 1 && indentStack[len(indentStack)-1] > indent {
					tokens = append(tokens, Token{DEDENT, "", line, 1})
					indentStack = indentStack[:len(indentStack)-1]
				}
			}
		}

		i, line, col = skipWhitespaceExceptNewline(runes, i, line, col)

		if i >= len(runes) {
			break
		}

		start := i
		startCol := col

		if runes[i] == '\n' {
			tokens = append(tokens, Token{NEWLINE, "\n", line, startCol})
			i++
			line++
			col = 1

		} else if runes[i] == '#' {
			i, col = skipUntilNewline(runes, i, col)

		} else if runes[i] == '"' {
			i++
			col++
			start = i
			startCol = col

			i, line, col = skipUntilDoubleQuote(runes, i, line, col)

			text := string(runes[start:i])
			tokens = append(tokens, Token{STRING_LIT, text, line, startCol})

			if i < len(runes) {
				i++
				col++
			}

		} else if i+1 < len(runes) && isTwoCharOperator(runes[i:i+2]) {
			text := string(runes[start : i+2])
			kind := twoCharTokenKind(text)
			i += 2
			col += 2

			tokens = append(tokens, Token{kind, text, line, startCol})

		} else if unicode.IsLetter(runes[i]) || runes[i] == '_' {
			i, col = skipAlphaNumericUnderscore(runes, i, col)

			text := string(runes[start:i])
			kind := keywordTokenKind(text)
			tokens = append(tokens, Token{kind, text, line, startCol})

		} else if unicode.IsDigit(runes[i]) {
			var hasDecimal bool
			i, col, hasDecimal = skipDigitsWithOneDot(runes, i, col)

			text := string(runes[start:i])
			var kind TokenKind
			if hasDecimal {
				kind = FLOAT_LIT
			} else {
				kind = INT_LIT
			}

			tokens = append(tokens, Token{kind, text, line, startCol})

		} else {
			text := string(runes[i])
			kind := singleCharTokenKind(runes[i])
			i++
			col++

			tokens = append(tokens, Token{kind, text, line, startCol})
		}
	}

	for len(indentStack) > 1 {
		tokens = append(tokens, Token{DEDENT, "", line, col})
		indentStack = indentStack[:len(indentStack)-1]
	}

	tokens = append(tokens, Token{EOF, "", line, col})
	return tokens
}

func countIndent(runes []rune, i, col int) (int, int, int) {
	indent := 0
	for i < len(runes) && (runes[i] == ' ' || runes[i] == '\t') {
		if runes[i] == '\t' {
			indent += 4
		} else {
			indent++
		}
		i++
		col++
	}

	return i, col, indent
}

func skipWhitespaceExceptNewline(runes []rune, i, line, col int) (int, int, int) {
	for i < len(runes) && unicode.IsSpace(runes[i]) && runes[i] != '\n' {
		col++
		i++
	}

	return i, line, col
}

func skipUntilNewline(runes []rune, i, col int) (int, int) {
	for i < len(runes) && runes[i] != '\n' {
		i++
		col++
	}

	return i, col
}

func skipUntilDoubleQuote(runes []rune, i, line, col int) (int, int, int) {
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

	return i, line, col
}

func skipAlphaNumericUnderscore(runes []rune, i, col int) (int, int) {
	for i < len(runes) && (unicode.IsLetter(runes[i]) ||
		unicode.IsDigit(runes[i]) ||
		runes[i] == '_') {
		i++
		col++
	}

	return i, col
}

func skipDigitsWithOneDot(runes []rune, i, col int) (int, int, bool) {
	for i < len(runes) && unicode.IsDigit(runes[i]) {
		i++
		col++
	}

	hasDecimal := false
	if i < len(runes) && runes[i] == '.' && i+1 < len(runes) &&
		unicode.IsDigit(runes[i+1]) {
		hasDecimal = true
		i++
		col++

		for i < len(runes) && unicode.IsDigit(runes[i]) {
			i++
			col++
		}
	}

	return i, col, hasDecimal
}

func isTwoCharOperator(runes []rune) bool {
	if len(runes) < 2 {
		return false
	}

	return (runes[0] == '=' && runes[1] == '=') ||
		(runes[0] == '!' && runes[1] == '=') ||
		(runes[0] == '-' && runes[1] == '>')
}

func twoCharTokenKind(text string) TokenKind {
	switch text {
	case "==":
		return DOUBLE_EQUAL
	case "!=":
		return NOT_EQUAL
	case "->":
		return ARROW
	default:
		return INVALID
	}
}

func singleCharTokenKind(r rune) TokenKind {
	switch r {
	case '+':
		return PLUS
	case '-':
		return MINUS
	case '*':
		return ASTERISK
	case '/':
		return FORWARD_SLASH
	case '%':
		return PERCENT
	case '=':
		return EQUAL
	case '<':
		return LESS_THAN
	case '>':
		return GREATER_THAN
	case '(':
		return OPEN_PAREN
	case ')':
		return CLOSE_PAREN
	case '[':
		return OPEN_BRACKET
	case ']':
		return CLOSE_BRACKET
	case ',':
		return COMMA
	case ':':
		return COLON
	case '.':
		return DOT
	case '_':
		return UNDERSCORE
	default:
		return INVALID
	}
}
