package dupher

import "github.com/RainingComputers/deepslate/pkg/transpilers"

func Signatures(
	node ProgramNode,
) ([]transpilers.FuncMetadata, error) {
	var result []transpilers.FuncMetadata

	for _, declNode := range node.Decls {
		funcNode, ok := declNode.(*FuncDeclNode)
		if !ok {
			continue
		}

		funcName := trimSpecSuffix(funcNode.Name)

		var args []string
		var argNames []string

		for _, p := range funcNode.Params {
			paramType, err := type_(p.Type)
			if err != nil {
				return nil, err
			}

			args = append(args, paramType)
			argNames = append(argNames, p.Name)
		}

		result = append(result, transpilers.FuncMetadata{
			Args:     args,
			ArgNames: argNames,
			FuncType: transpilers.FuncTypeProgram,
			ImplName: funcName,
		})
	}

	return result, nil
}
