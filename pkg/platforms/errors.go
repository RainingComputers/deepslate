package platforms

import "fmt"

type PlatformError struct {
	Message string
	Err     error
}

func (e *PlatformError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("platform: %s: %v", e.Message, e.Err)
	}

	return fmt.Sprintf("platform: %s", e.Message)
}

func (e *PlatformError) Unwrap() error {
	return e.Err
}

type PlatformIsolateDoesNotExistError struct {
	Name string
	Err  error
}

func (e *PlatformIsolateDoesNotExistError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("platform: isolate %s does not exist: %v", e.Name, e.Err)
	}

	return fmt.Sprintf("platform: isolate %s does not exist", e.Name)
}

func (e *PlatformIsolateDoesNotExistError) Unwrap() error {
	return e.Err
}

type PlatformVarDoesNotExistError struct {
	IsolateName string
	VarName     string
}

func (e *PlatformVarDoesNotExistError) Error() string {
	return fmt.Sprintf(
		"platform: variable %s does not exist in isolate %s",
		e.VarName,
		e.IsolateName,
	)
}
