package imports

type ImportError struct {
	Message string
}

func (e *ImportError) Error() string {
	return e.Message
}
