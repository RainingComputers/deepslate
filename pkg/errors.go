package deepslate

import "fmt"

type IsolateError struct {
	Message string
}

func (e *IsolateError) Error() string {
	return fmt.Sprintf("isolate error: %s", e.Message)
}
