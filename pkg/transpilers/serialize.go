package transpilers

import (
	"github.com/vmihailenco/msgpack/v5"
)

func DeserFuncMetadataOptional(
	data []byte,
) (FuncMetadataOptional, error) {
	var result FuncMetadataOptional

	err := msgpack.Unmarshal(data, &result)
	if err != nil {
		return FuncMetadataOptional{}, err
	}

	return result, nil
}
