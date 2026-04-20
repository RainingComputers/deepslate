package dython

type TokenKind int

const (
	EOF TokenKind = iota
	INVALID
	NEWLINE
	INDENT
	DEDENT
	DEF
	ASYNC
	AWAIT
	IF
	ELIF
	ELSE
	FOR
	WHILE
	MATCH
	CASE
	RETURN
	IN
	TRUE
	FALSE
	NOT
	OR
	AND
	INT
	BOOL
	STR
	FLOAT
	BYTES
	DSERROR
	LIST
	DICT
	QUEUE
	IDENT
	INT_LIT
	FLOAT_LIT
	STRING_LIT
	BYTES_LIT
	COLON
	ARROW
	COMMA
	DOT
	OPEN_PAREN
	CLOSE_PAREN
	OPEN_SQUARE
	CLOSE_SQUARE
	EQUAL
	DOUBLE_EQUAL
	NOT_EQUAL
	LESS_THAN
	GREATER_THAN
	LESS_EQUAL
	GREATER_EQUAL
	PLUS
	MINUS
	ASTERISK
	FORWARD_SLASH
	PERCENT
	PIPE
	ENUMERATE
	ISINSTANCE
	DPSLIO
	CREATE_TASK
	PUT
	GET
	WAITGROUP
	LOCK
	DONE
	ACQUIRE
	RELEASE
	SELECT
	OPEN_CURLY
	CLOSE_CURLY
	WALRUS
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
	case INVALID:
		return "INVALID"
	case NEWLINE:
		return "NEWLINE"
	case INDENT:
		return "INDENT"
	case DEDENT:
		return "DEDENT"
	case DEF:
		return "def"
	case ASYNC:
		return "async"
	case AWAIT:
		return "await"
	case IF:
		return "if"
	case ELIF:
		return "elif"
	case ELSE:
		return "else"
	case FOR:
		return "for"
	case WHILE:
		return "while"
	case MATCH:
		return "match"
	case CASE:
		return "case"
	case RETURN:
		return "return"
	case IN:
		return "in"
	case TRUE:
		return "True"
	case FALSE:
		return "False"
	case NOT:
		return "not"
	case OR:
		return "or"
	case AND:
		return "and"
	case INT:
		return "int"
	case BOOL:
		return "bool"
	case STR:
		return "str"
	case FLOAT:
		return "float"
	case BYTES:
		return "bytes"
	case DSERROR:
		return "DSError"
	case LIST:
		return "list"
	case DICT:
		return "dict"
	case QUEUE:
		return "Queue"
	case IDENT:
		return "IDENT"
	case INT_LIT:
		return "INT_LIT"
	case FLOAT_LIT:
		return "FLOAT_LIT"
	case STRING_LIT:
		return "STRING_LIT"
	case BYTES_LIT:
		return "BYTES_LIT"
	case COLON:
		return ":"
	case ARROW:
		return "->"
	case COMMA:
		return ","
	case DOT:
		return "."
	case OPEN_PAREN:
		return "("
	case CLOSE_PAREN:
		return ")"
	case OPEN_SQUARE:
		return "["
	case CLOSE_SQUARE:
		return "]"
	case EQUAL:
		return "="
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
	case PIPE:
		return "|"
	case ENUMERATE:
		return "enumerate"
	case ISINSTANCE:
		return "isinstance"
	case DPSLIO:
		return "dpslio"
	case CREATE_TASK:
		return "create_task"
	case PUT:
		return "put"
	case GET:
		return "get"
	case WAITGROUP:
		return "WaitGroup"
	case LOCK:
		return "Lock"
	case DONE:
		return "done"
	case ACQUIRE:
		return "acquire"
	case RELEASE:
		return "release"
	case SELECT:
		return "select"
	case OPEN_CURLY:
		return "{"
	case CLOSE_CURLY:
		return "}"
	case WALRUS:
		return ":="
	default:
		return "UNKNOWN"
	}
}

func keywordTokenKind(word string) TokenKind {
	switch word {
	case "def":
		return DEF
	case "async":
		return ASYNC
	case "await":
		return AWAIT
	case "if":
		return IF
	case "elif":
		return ELIF
	case "else":
		return ELSE
	case "for":
		return FOR
	case "while":
		return WHILE
	case "match":
		return MATCH
	case "case":
		return CASE
	case "return":
		return RETURN
	case "in":
		return IN
	case "True":
		return TRUE
	case "False":
		return FALSE
	case "not":
		return NOT
	case "or":
		return OR
	case "and":
		return AND
	case "int":
		return INT
	case "bool":
		return BOOL
	case "str":
		return STR
	case "float":
		return FLOAT
	case "bytes":
		return BYTES
	case "DSError":
		return DSERROR
	case "list":
		return LIST
	case "dict":
		return DICT
	case "Queue":
		return QUEUE
	case "enumerate":
		return ENUMERATE
	case "isinstance":
		return ISINSTANCE
	case "dpslio":
		return DPSLIO
	case "create_task":
		return CREATE_TASK
	case "put":
		return PUT
	case "get":
		return GET
	case "WaitGroup":
		return WAITGROUP
	case "Lock":
		return LOCK
	case "done":
		return DONE
	case "acquire":
		return ACQUIRE
	case "release":
		return RELEASE
	case "select":
		return SELECT
	default:
		return IDENT
	}
}
