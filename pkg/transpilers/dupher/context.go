package dupher

import (
	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

type transpileContext struct {
	*transpilers.Context
	imports map[string]transpilers.ImportMetadata
}

func newTranspileContext(
	imports map[string]transpilers.ImportMetadata,
) *transpileContext {
	return &transpileContext{
		Context: transpilers.NewContext(isVolatile),
		imports: imports,
	}
}

func (ctx *transpileContext) packageMeta(
	pkg string,
) (transpilers.ImportMetadata, bool) {
	meta, ok := ctx.imports[pkg]

	return meta, ok
}
