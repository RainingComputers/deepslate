package dupher

import "fmt"

type TokenKind int

const (
	EOF TokenKind = iota
	INVALID
	PACKAGE
	IMPORT
	FUNC
	VAR
	GO
	IF
	ELSE
	FOR
	RANGE
	SWITCH
	CASE
	DEFAULT
	SELECT
	RETURN
	CHAN
	MAKE
	MAP
	TRUE
	FALSE
	INT
	FLOAT
	STRING
	IDENT
	PLUS
	MINUS
	ASTERISK
	FORWARD_SLASH
	PERCENT
	DOUBLE_EQUAL
	NOT_EQUAL
	LESS_THAN
	GREATER_THAN
	LESS_EQUAL
	GREATER_EQUAL
	DOUBLE_AMPERSAND
	DOUBLE_PIPE
	EQUAL
	WALRUS
	RECV
	BANG
	OPEN_PAREN
	CLOSE_PAREN
	OPEN_CURLY
	CLOSE_CURLY
	OPEN_SQUARE
	CLOSE_SQUARE
	COMMA
	COLON
	DOT
	DOUBLE_QUOTE
	ADD
	DONE
	LOCK
	UNLOCK
	WAIT
)

type Token struct {
	Kind TokenKind
	Text string
	Line int
	Col  int
}

func tokenKindString(kind TokenKind) string {
	switch kind {
	case EOF:
		return "EOF"
	case PACKAGE:
		return "package"
	case IMPORT:
		return "import"
	case FUNC:
		return "func"
	case VAR:
		return "var"
	case GO:
		return "go"
	case IF:
		return "if"
	case ELSE:
		return "else"
	case FOR:
		return "for"
	case RANGE:
		return "range"
	case SWITCH:
		return "switch"
	case CASE:
		return "case"
	case DEFAULT:
		return "default"
	case SELECT:
		return "select"
	case RETURN:
		return "return"
	case CHAN:
		return "chan"
	case MAKE:
		return "make"
	case MAP:
		return "map"
	case TRUE:
		return "true"
	case FALSE:
		return "false"
	case INT:
		return "integer"
	case FLOAT:
		return "float"
	case STRING:
		return "string"
	case IDENT:
		return "identifier"
	case PLUS:
		return "+"
	case MINUS:
		return "-"
	case ASTERISK:
		return "*"
	case FORWARD_SLASH:
		return "/"
	case PERCENT:
		return "%"
	case DOUBLE_EQUAL:
		return "=="
	case NOT_EQUAL:
		return "!="
	case LESS_THAN:
		return "<"
	case GREATER_THAN:
		return ">"
	case LESS_EQUAL:
		return "<="
	case GREATER_EQUAL:
		return ">="
	case DOUBLE_AMPERSAND:
		return "&&"
	case DOUBLE_PIPE:
		return "||"
	case EQUAL:
		return "="
	case WALRUS:
		return ":="
	case RECV:
		return "<-"
	case BANG:
		return "!"
	case OPEN_PAREN:
		return "("
	case CLOSE_PAREN:
		return ")"
	case OPEN_CURLY:
		return "{"
	case CLOSE_CURLY:
		return "}"
	case OPEN_SQUARE:
		return "["
	case CLOSE_SQUARE:
		return "]"
	case COMMA:
		return ","
	case COLON:
		return ":"
	case DOT:
		return "."
	case DOUBLE_QUOTE:
		return "\""
	case ADD:
		return "Add"
	case DONE:
		return "Done"
	case LOCK:
		return "Lock"
	case UNLOCK:
		return "Unlock"
	case WAIT:
		return "Wait"
	default:
		return fmt.Sprintf("token(%d)", kind)
	}
}
