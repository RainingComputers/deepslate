package platforms

import "fmt"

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
