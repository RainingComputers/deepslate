package dython

import (
	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

type transpileContext struct {
	*transpilers.Context
	imports func(string) (transpilers.FuncMetadataOptional, error)
}

func newTranspileContext(
	imports func(string) (transpilers.FuncMetadataOptional, error),
) *transpileContext {
	return &transpileContext{
		Context: transpilers.NewContext(isVolatile),
		imports: imports,
	}
}

func (ctx *transpileContext) funcMeta(
	name string,
) (transpilers.FuncMetadataOptional, error) {
	return ctx.imports(name)
}
