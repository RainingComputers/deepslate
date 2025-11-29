package main

import "fmt"

type FFIWorkerError struct {
	Message string
}

func (e *FFIWorkerError) Error() string {
	return fmt.Sprintf("python worker: %s", e.Message)
}
