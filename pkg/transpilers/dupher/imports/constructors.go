package imports

import (
	"go/types"
)

func contextFuncType(
	ctx types.Type, param types.Type,
) *types.Signature {
	return types.NewSignatureType(
		nil, nil, nil,
		types.NewTuple(types.NewVar(0, nil, "", ctx)),
		types.NewTuple(types.NewVar(0, nil, "", param)),
		false,
	)
}

func contextRetFuncType(
	ctx types.Type, results *types.Tuple,
) *types.Signature {
	vars := make([]*types.Var, results.Len()+1)

	vars[0] = types.NewVar(0, nil, "", ctx)
	for i := 0; i < results.Len(); i++ {
		vars[i+1] = types.NewVar(0, nil, "", coerceErrorType(results.At(i).Type()))
	}

	return types.NewSignatureType(
		nil, nil, nil,
		types.NewTuple(vars...),
		nil,
		false,
	)
}

func coerceErrorType(type_ types.Type) types.Type {
	named, ok := type_.(*types.Named)
	if !ok {
		return type_
	}

	if named.Obj().Pkg() == nil && named.Obj().Name() == "error" {
		return types.NewPointer(types.Typ[types.String])
	}

	return type_
}
