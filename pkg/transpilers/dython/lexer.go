package dython

import (
	"unicode"
)

type indentType int

const (
	SPACE indentType = iota
	TAB
	MIXED
)

type indentInfo struct {
	count uint
	itype indentType
}

func Tokenize(source string) []Token {
	var tokens []Token

	runes := []rune(source)
	i := 0
	line := 1
	col := 1
	indentDepth := 0
	indentStack := []indentInfo{{count: 0, itype: SPACE}}

	for i < len(runes) {
		lineStart := col == 1

		if lineStart && i < len(runes) {

			var indent indentInfo
			i, col, indent = countIndent(runes, i, col)
			if i >= len(runes) {
				break
			}

			if runes[i] == '\n' {
				i++
				line++
				col = 1
				continue
			}

			if indentDepth == 0 {
				kinds := diffIndent(indent, &indentStack)
				for _, kind := range kinds {
					tokens = append(tokens, Token{kind, "", line, 1})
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

			if indentDepth == 0 {
				tokens = append(tokens, Token{NEWLINE, "\n", line, startCol})
			}
			i++
			line++
			col = 1

		} else if runes[i] == '#' {

			i, col = skipUntilNewline(runes, i, col)

		} else if runes[i] == 'b' && i+1 < len(runes) && runes[i+1] == '"' {

			i += 2
			col += 2
			start = i
			startCol = col

			i, line, col = skipUntilQuote(runes, i, line, col, false)

			tokens = append(
				tokens,
				Token{BYTES_LIT, string(runes[start:i]), line, startCol},
			)

			if i < len(runes) {
				i++
				col++
			}

		} else if runes[i] == '"' {

			i++
			col++
			start = i
			startCol = col

			i, line, col = skipUntilQuote(runes, i, line, col, false)

			tokens = append(
				tokens,
				Token{STRING_LIT, string(runes[start:i]), line, startCol},
			)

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

			indentDepth = diffIndentDepth(indentDepth, kind)

			tokens = append(tokens, Token{kind, text, line, startCol})
		}
	}

	kinds := autoDedent(&indentStack)
	for _, kind := range kinds {
		tokens = append(tokens, Token{kind, "", line, col})
	}

	tokens = append(tokens, Token{EOF, "", line, col})
	return tokens
}

func countIndent(runes []rune, i, col int) (int, int, indentInfo) {
	indent := uint(0)
	hasSpace := false
	hasTab := false

	for i < len(runes) && (runes[i] == ' ' || runes[i] == '\t') {
		if runes[i] == '\t' {
			indent += 4
			hasTab = true
		} else {
			indent++
			hasSpace = true
		}
		i++
		col++
	}

	var itype indentType
	if hasSpace && hasTab {
		itype = MIXED
	} else if hasTab {
		itype = TAB
	} else {
		itype = SPACE
	}

	return i, col, indentInfo{count: indent, itype: itype}
}

func diffIndent(curr indentInfo, stack *[]indentInfo) []TokenKind {
	var kinds []TokenKind

	if curr.itype == MIXED {
		return []TokenKind{INVALID}
	}

	currLevel := (*stack)[len(*stack)-1]

	if curr.count > currLevel.count {

		kinds = append(kinds, INDENT)
		*stack = append(*stack, curr)

	} else if curr.count < currLevel.count {

		eachDedent := func() bool {
			return len(*stack) > 1 && (*stack)[len(*stack)-1].count > curr.count
		}

		for eachDedent() {
			kinds = append(kinds, DEDENT)
			*stack = (*stack)[:len(*stack)-1]
		}

	}

	return kinds
}

func diffIndentDepth(depth int, kind TokenKind) int {
	switch kind {
	case OPEN_PAREN, OPEN_SQUARE, OPEN_CURLY:
		return depth + 1
	case CLOSE_PAREN, CLOSE_SQUARE, CLOSE_CURLY:
		if depth > 0 {
			return depth - 1
		}
	}

	return depth
}

func autoDedent(stack *[]indentInfo) []TokenKind {
	var kinds []TokenKind

	for len(*stack) > 1 {
		kinds = append(kinds, DEDENT)
		*stack = (*stack)[:len(*stack)-1]
	}

	return kinds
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

func skipUntilQuote(runes []rune, i, line, col int, single bool) (int, int, int) {
	quote := '"'
	if single {
		quote = '\''
	}

	for i < len(runes) && runes[i] != quote {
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
		(runes[0] == '-' && runes[1] == '>') ||
		(runes[0] == ':' && runes[1] == '=') ||
		(runes[0] == '<' && runes[1] == '=') ||
		(runes[0] == '>' && runes[1] == '=')
}

func twoCharTokenKind(text string) TokenKind {
	switch text {
	case "==":
		return DOUBLE_EQUAL
	case "!=":
		return NOT_EQUAL
	case "->":
		return ARROW
	case ":=":
		return WALRUS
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
	case '|':
		return PIPE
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
		return OPEN_SQUARE
	case ']':
		return CLOSE_SQUARE
	case ',':
		return COMMA
	case ':':
		return COLON
	case '.':
		return DOT
	case '{':
		return OPEN_CURLY
	case '}':
		return CLOSE_CURLY
	default:
		return INVALID
	}
}
