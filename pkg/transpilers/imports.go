package transpilers

type FuncType int

const (
	FuncTypePure FuncType = iota
	FuncTypeImpure
	FuncTypeBlock
	FuncTypeProgram
)

type StrError = string

type FuncMetadata struct {
	Args     []string `msgpack:"args"`
	ArgNames []string `msgpack:"arg_names"`
	Ret      []string `msgpack:"ret"`
	TypeArg  string   `msgpack:"type_arg"`
	Err      StrError `msgpack:"err"`
	FuncType FuncType `msgpack:"func_type"`
	ImplName string   `msgpack:"impl_name"`
}

type FuncMetadataOptional struct {
	Ok       bool         `msgpack:"ok"`
	Metadata FuncMetadata `msgpack:"metadata"`
}

type ImportMetadata struct {
	Funcs map[string]FuncMetadata
}
