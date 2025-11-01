package dupher

import (
	"fmt"
	"strings"
)

type sourceError interface {
	error
	GetMessage() string
	GetLine() int
	GetColumn() int
	GetSource() string
}

func caret(sourceLine string, column int) string {
	var caret strings.Builder

	for i := 0; i < len(sourceLine) && i < column-1; i++ {
		if sourceLine[i] == '\t' {
			caret.WriteByte('\t')
		} else {
			caret.WriteByte(' ')
		}
	}

	caret.WriteByte('^')

	return caret.String()
}

func format(err sourceError, prefix string) string {
	message := err.GetMessage()
	line := err.GetLine()
	column := err.GetColumn()
	source := err.GetSource()

	if source == "" {
		return fmt.Sprintf("%s: line %d:%d: %s", prefix, line, column, message)
	}

	lines := strings.Split(source, "\n")

	if line <= 0 || line > len(lines) {
		return fmt.Sprintf("%s: line %d:%d: %s", prefix, line, column, message)
	}

	sourceLine := lines[line-1]
	caretLine := caret(sourceLine, column)

	return fmt.Sprintf(
		"%s: line %d:%d: %s\n\t%s\n\t%s",
		prefix,
		line,
		column,
		message,
		sourceLine,
		caretLine,
	)
}

type ParseError struct {
	Message string
	Line    int
	Column  int
	Source  string
}

func (e *ParseError) GetMessage() string { return e.Message }

func (e *ParseError) GetLine() int { return e.Line }

func (e *ParseError) GetColumn() int { return e.Column }

func (e *ParseError) GetSource() string { return e.Source }

func (e *ParseError) Error() string {
	return format(e, "parse error")
}

type TranspileError struct {
	Message string
	Node    Node
	Source  string
}

func (e *TranspileError) GetMessage() string { return e.Message }

func (e *TranspileError) GetLine() int {
	if e.Node == nil {
		return 0
	}

	_, line, _ := e.Node.Loc()
	return line
}

func (e *TranspileError) GetColumn() int {
	if e.Node == nil {
		return 0
	}
	_, _, column := e.Node.Loc()
	return column
}

func (e *TranspileError) GetSource() string { return e.Source }

func (e *TranspileError) Error() string {
	if e.Node == nil {
		return fmt.Sprintf("transpile error: %s", e.Message)
	}

	return format(e, "transpiler error")
}

type IsolateError struct {
	Message string
}

func (e *IsolateError) Error() string {
	return fmt.Sprintf("isolate error: %s", e.Message)
}

type PlatformError struct {
	Message string
	Err     error
}

func (e *PlatformError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("platform error: %s: %v", e.Message, e.Err)
	}
	return fmt.Sprintf("platform error: %s", e.Message)
}

func (e *PlatformError) Unwrap() error {
	return e.Err
}
