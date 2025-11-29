package py_sharedlib

import (
	"context"

	"github.com/RainingComputers/deepslate/pkg/inspector"
	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/RainingComputers/deepslate/pkg/platforms/postgres"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dython"
)

func Transpile(source string) (string, error) {
	tokens := dython.Tokenize(source)

	ast, err := dython.Parse(tokens, source)
	if err != nil {
		return "", err
	}

	output, err := dython.Transpile(*ast, source)
	if err != nil {
		return "", err
	}

	return output, nil
}

func NewPostgres(
	id uint,
	dburl string,
	addr string,
	interval uint,
	timerRes uint,
	limit uint,
) (platforms.Platform, error) {
	return postgres.NewPostgres(id, dburl, addr, interval, timerRes, limit)
}

func SpawnInspector(
	platform platforms.Platform,
	addr string,

) context.CancelFunc {
	return inspector.SpawnInspector(platform, addr)
}
