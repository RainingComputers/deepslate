package dupher

import (
	"unicode"
)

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
			tokens = append(tokens, Token{DOUBLE_QUOTE, "\"", line, startCol})
			i++
			col++
			start = i
			startCol = col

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

			tokens = append(tokens, Token{STRING, string(runes[start:i]), line, startCol})

			if i < len(runes) {
				tokens = append(tokens, Token{DOUBLE_QUOTE, "\"", line, col})
				i++
				col++
			}

		} else if i+1 < len(runes) && ((runes[i] == '=' && runes[i+1] == '=') ||
			(runes[i] == '!' && runes[i+1] == '=') ||
			(runes[i] == '&' && runes[i+1] == '&') ||
			(runes[i] == '|' && runes[i+1] == '|') ||
			(runes[i] == ':' && runes[i+1] == '=') ||
			(runes[i] == '<' && runes[i+1] == '-')) {
			text := string(runes[start : i+2])
			var kind TokenKind
			switch text {
			case "==":
				kind = DOUBLE_EQUAL
			case "!=":
				kind = NOT_EQUAL
			case "&&":
				kind = DOUBLE_AMPERSAND
			case "||":
				kind = DOUBLE_PIPE
			case ":=":
				kind = WALRUS
			case "<-":
				kind = RECV
			}
			i += 2
			col += 2
			tokens = append(tokens, Token{kind, text, line, startCol})

		} else if unicode.IsLetter(runes[i]) || runes[i] == '_' {
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
				col++
			}

			text := string(runes[start:i])
			var kind TokenKind
			switch text {
			case "package":
				kind = PACKAGE
			case "import":
				kind = IMPORT
			case "func":
				kind = FUNC
			case "var":
				kind = VAR
			case "go":
				kind = GO
			case "if":
				kind = IF
			case "else":
				kind = ELSE
			case "for":
				kind = FOR
			case "range":
				kind = RANGE
			case "switch":
				kind = SWITCH
			case "case":
				kind = CASE
			case "default":
				kind = DEFAULT
			case "select":
				kind = SELECT
			case "return":
				kind = RETURN
			case "chan":
				kind = CHAN
			case "make":
				kind = MAKE
			case "true":
				kind = TRUE
			case "false":
				kind = FALSE
			default:
				kind = IDENT
			}
			tokens = append(tokens, Token{kind, text, line, startCol})

		} else if unicode.IsDigit(runes[i]) {
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
				col++
			}

			hasDecimal := false
			if i < len(runes) && runes[i] == '.' && i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				hasDecimal = true
				i++
				col++
				for i < len(runes) && unicode.IsDigit(runes[i]) {
					i++
					col++
				}
			}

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
			var kind TokenKind
			switch runes[i] {
			case '+':
				kind = PLUS
			case '-':
				kind = MINUS
			case '*':
				kind = ASTERISK
			case '/':
				kind = FORWARD_SLASH
			case '=':
				kind = EQUAL
			case '<':
				kind = LESS_THAN
			case '>':
				kind = GREATER_THAN
			case '!':
				kind = BANG
			case '(':
				kind = OPEN_PAREN
			case ')':
				kind = CLOSE_PAREN
			case '{':
				kind = OPEN_CURLY
			case '}':
				kind = CLOSE_CURLY
			case '[':
				kind = OPEN_SQUARE
			case ']':
				kind = CLOSE_SQUARE
			case ',':
				kind = COMMA
			case ':':
				kind = COLON
			case '.':
				kind = DOT
			default:
				kind = INVALID
			}
			i++
			col++
			tokens = append(tokens, Token{kind, text, line, startCol})
		}
	}

	tokens = append(tokens, Token{EOF, "", line, col})
	return tokens
}
