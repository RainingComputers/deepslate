package dupher

import (
	"unicode"
)

func Tokenize(source string) []Token {
	var tokens []Token

	runes := []rune(source)
	i := 0
	line := 1
	col := 1

	for i < len(runes) {
		i, line, col = skipWhitespace(runes, i, line, col)

		if i >= len(runes) {
			break
		}

		start := i
		startCol := col

		if runes[i] == '"' {

			tokens = append(tokens, Token{DOUBLE_QUOTE, "\"", line, startCol})
			i++
			col++
			start = i
			startCol = col

			i, line, col = skipUntilDoubleQuote(runes, i, line, col)

			tokens = append(tokens, Token{STRING, string(runes[start:i]), line, startCol})

			if i < len(runes) {
				tokens = append(tokens, Token{DOUBLE_QUOTE, "\"", line, col})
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
				kind = FLOAT
			} else {
				kind = INT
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

	tokens = append(tokens, Token{EOF, "", line, col})
	return tokens
}

func skipWhitespace(runes []rune, i, line, col int) (int, int, int) {
	for i < len(runes) {
		if unicode.IsSpace(runes[i]) {
			if runes[i] == '\n' {
				line++
				col = 1
			} else {
				col++
			}

			i++
		} else if i+1 < len(runes) && runes[i] == '/' && runes[i+1] == '/' {
			i += 2
			col += 2

			for i < len(runes) && runes[i] != '\n' {
				i++
				col++
			}
		} else {
			break
		}
	}

	return i, line, col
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
		(runes[0] == '&' && runes[1] == '&') ||
		(runes[0] == '|' && runes[1] == '|') ||
		(runes[0] == ':' && runes[1] == '=') ||
		(runes[0] == '<' && runes[1] == '-') ||
		(runes[0] == '<' && runes[1] == '=') ||
		(runes[0] == '>' && runes[1] == '=')
}

func keywordTokenKind(text string) TokenKind {
	switch text {
	case "package":
		return PACKAGE
	case "import":
		return IMPORT
	case "func":
		return FUNC
	case "var":
		return VAR
	case "go":
		return GO
	case "if":
		return IF
	case "else":
		return ELSE
	case "for":
		return FOR
	case "range":
		return RANGE
	case "switch":
		return SWITCH
	case "case":
		return CASE
	case "default":
		return DEFAULT
	case "select":
		return SELECT
	case "return":
		return RETURN
	case "chan":
		return CHAN
	case "make":
		return MAKE
	case "map":
		return MAP
	case "true":
		return TRUE
	case "false":
		return FALSE
	case "Add":
		return ADD
	case "Done":
		return DONE
	case "Lock":
		return LOCK
	case "Unlock":
		return UNLOCK
	case "Wait":
		return WAIT
	default:
		return IDENT
	}
}

func twoCharTokenKind(text string) TokenKind {
	switch text {
	case "==":
		return DOUBLE_EQUAL
	case "!=":
		return NOT_EQUAL
	case "&&":
		return DOUBLE_AMPERSAND
	case "||":
		return DOUBLE_PIPE
	case ":=":
		return WALRUS
	case "<-":
		return RECV
	case "<=":
		return LESS_EQUAL
	case ">=":
		return GREATER_EQUAL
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
	case '!':
		return BANG
	case '(':
		return OPEN_PAREN
	case ')':
		return CLOSE_PAREN
	case '{':
		return OPEN_CURLY
	case '}':
		return CLOSE_CURLY
	case '[':
		return OPEN_SQUARE
	case ']':
		return CLOSE_SQUARE
	case ',':
		return COMMA
	case ':':
		return COLON
	case '.':
		return DOT
	default:
		return INVALID
	}
}
