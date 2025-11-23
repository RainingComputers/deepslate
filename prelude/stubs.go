package prelude

import "time"

func HttpListen(
	method string,
	url string,
) ([]byte, error) {
	panic("this is a stub function only to be used in .dupher.go files")
}

func HttpRequest(
	method string,
	url string,
	headers map[string]string,
	data []byte,
) ([]byte, error) {
	panic("this is a stub function only to be used in .dupher.go files")
}

func Sleep(duration time.Duration) {
	panic("this is a stub function only to be used in .dupher.go files")
}

func JsonMarshal(value any) ([]byte, error) {
	panic("this is a stub function only to be used in .dupher.go files")
}

func JsonUnmarshal[T any](data []byte) (T, error) {
	panic("this is a stub function only to be used in .dupher.go files")
}
