package main

import "fmt"

type FFIWorkerError struct {
	Message string
}

func (e *FFIWorkerError) Error() string {
	return fmt.Sprintf("ffi worker: %s", e.Message)
}

type FFIError struct {
	Message string
	Err     error
}

func (e *FFIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("ffi: %s: %v", e.Message, e.Err)
	}

	return fmt.Sprintf("ffi: %s", e.Message)
}

func (e *FFIError) Unwrap() error {
	return e.Err
}
