package dupher

import (
	"fmt"
	"strings"
)

type SourceError interface {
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

func format(err SourceError) string {
	message := err.GetMessage()
	line := err.GetLine()
	column := err.GetColumn()
	source := err.GetSource()

	if source == "" {
		return fmt.Sprintf("line %d:%d: %s", line, column, message)
	}

	lines := strings.Split(source, "\n")

	if line <= 0 || line > len(lines) {
		return fmt.Sprintf("line %d:%d: %s", line, column, message)
	}

	sourceLine := lines[line-1]
	caretLine := caret(sourceLine, column)

	return fmt.Sprintf("line %d:%d: %s\n\t%s\n\t%s", line, column, message, sourceLine, caretLine)
}

type ParseError struct {
	Message string
	Line    int
	Column  int
	Source  string
}

func (e *ParseError) GetMessage() string { return e.Message }
func (e *ParseError) GetLine() int       { return e.Line }
func (e *ParseError) GetColumn() int     { return e.Column }
func (e *ParseError) GetSource() string  { return e.Source }

func (e *ParseError) Error() string {
	return format(e)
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

	pos := e.Node.Pos()
	line, _ := getLineColumn(e.Source, pos)
	return line
}

func (e *TranspileError) GetColumn() int {
	if e.Node == nil {
		return 0
	}
	pos := e.Node.Pos()
	_, column := getLineColumn(e.Source, pos)
	return column
}

func (e *TranspileError) GetSource() string { return e.Source }

func (e *TranspileError) Error() string {
	if e.Node == nil {
		return fmt.Sprintf("transpile error: %s", e.Message)
	}

	return format(e)
}

func getLineColumn(source string, pos int) (line, column int) {
	line = 1
	column = 1
	for i := 0; i < pos && i < len(source); i++ {
		if source[i] == '\n' {
			line++
			column = 1
		} else {
			column++
		}
	}

	return line, column
}
