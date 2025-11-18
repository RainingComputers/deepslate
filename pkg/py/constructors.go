package py

import (
	"fmt"
	"strings"
	"unicode"

	dupher "github.com/RainingComputers/dupher/pkg"
)

func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			result.WriteRune('_')
		}
		result.WriteRune(unicode.ToLower(r))
	}
	return result.String()
}

func indent(depth int) string {
	return strings.Repeat("    ", depth)
}

func bodyWrap(stmts []string, depth int, label string) string {
	var res string
	if label != "" {
		res = bodyLabelStartWrap(label)
	} else {
		res = "ds.body(\n"
	}

	for _, stmt := range stmts {
		res += stmt + ",\n"
	}
	res += indent(depth) + ")"

	return res
}

func label(position int) string {
	return fmt.Sprintf("__label_%d__", position)
}

func retVar(position int, idx int) string {
	return fmt.Sprintf("__return_%d_%d__", position, idx)
}

func listType(elemType string) string {
	return fmt.Sprintf("list[%s]", elemType)
}

func queueType(elemType string) string {
	return fmt.Sprintf("queue[%s]", elemType)
}

func tupleType(types []string) string {
	return fmt.Sprintf("tuple[%s]", strings.Join(types, ","))
}

func binaryOp(left, op, right string) string {
	return fmt.Sprintf("(%s) %s (%s)", left, op, right)
}

func unaryOp(op, operand string) string {
	return fmt.Sprintf("(%s%s)", op, operand)
}

func subscript(array, index string) string {
	return fmt.Sprintf("%s[%s]", array, index)
}

func addOp(operand string) string {
	return fmt.Sprintf("(%s + 1)", operand)
}

func lenCompare(counter, array string) string {
	return fmt.Sprintf("(%s < len(%s))", counter, array)
}

func stringLit(value string) string {
	return fmt.Sprintf("\"%s\"", value)
}

func list(elems []string) string {
	return "[" + strings.Join(elems, ", ") + "]"
}

func funcLit(returnType, body string) string {
	return fmt.Sprintf("lambda ctx: %s", body)
}

func retFunc(varNames []string, retTypes []string) string {
	params := []string{}
	setVars := []string{}

	for i, varName := range varNames {
		paramName := fmt.Sprintf("value%d", i)
		params = append(params, paramName)
		setVars = append(setVars, setVar(varName, paramName))
	}

	return fmt.Sprintf(
		"lambda ctx, %s: (%s)",
		strings.Join(params, ", "),
		strings.Join(setVars, ", "),
	)
}

func package_(name string) string {
	return ""
}

func importSpec(spec string) string {
	return fmt.Sprintf("    %s\n", spec)
}

func dupherImport() string {
	return "from deepslate import blocks as ds\n"
}

func flowFunc(name, params, body string) string {
	return fmt.Sprintf(
		"def %s(%s) -> ProgramBlock:\n    return ds.program(%s)\n",
		name,
		params,
		body,
	)
}

func param(name, typ string, hasComma bool) string {
	if hasComma {
		return fmt.Sprintf("%s: %s, ", name, typ)
	}

	return fmt.Sprintf("%s: %s", name, typ)
}

func indentStmt(depth int, stmt string) string {
	return fmt.Sprintf("%s%s", indent(depth), stmt)
}

func indentMultilineStmt(depth int, stmt string) string {
	lines := strings.Split(stmt, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent(depth) + line
		}
	}
	return strings.Join(lines, "\n")
}

func elemWithComma(elem string) string {
	return fmt.Sprintf("%s, ", elem)
}

func bodyLabelStartWrap(label string) string {
	return fmt.Sprintf("ds.body_labeled(\"%s\",\n", label)
}

func syncWrap(stmt string) string {
	return fmt.Sprintf("ds.sync(lambda ctx: %s)", stmt)
}

func retWrap(stmt string) string {
	return fmt.Sprintf("ds.ret(lambda ctx: %s)", stmt)
}

func ifWrap(cond string, yes string, no string) string {
	return fmt.Sprintf(
		"ds.if_block(lambda ctx: %s, %s, %s)",
		cond,
		yes,
		no,
	)
}

func funcCall(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("ds.%s(%s)", toSnakeCase(funcName), argsStr)
}

func getVar(name string, typ string) string {
	if typ == "error" {
		return fmt.Sprintf("ds.err_cast(ctx.get_var(\"%s\"))", name)
	}

	return fmt.Sprintf("ctx.get_var(\"%s\")", name)
}

func setVar(name string, value string) string {
	return fmt.Sprintf("ctx.set_var(\"%s\", (%s))", name, value)
}

func emptyBody() string {
	return "ds.body(ds.pass_block())"
}

func gotoWrap(name string) string {
	return fmt.Sprintf("ds.goto(\"%s\")", name)
}

func argsList(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
	retTypes []string,
) ([]string, []string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, nil, &dupher.TranspileError{
			Message: fmt.Sprintf(
				"%s requires %d argument(s)",
				funcName,
				len(argTypes),
			),
			Node: &node,
		}
	}

	var args []string
	for i, argNode := range argNodes {
		argNodeStr, argType, err := expr(ctx, argNode)
		if err != nil {
			return nil, nil, err
		}

		if argType != "nil" && argType != argTypes[i] {
			return nil, nil, &dupher.TranspileError{
				Message: fmt.Sprintf(
					"%s argument %d expects type %s but got %s",
					funcName,
					i+1,
					argTypes[i],
					argType,
				),
				Node: &node,
			}
		}

		if argType == "nil" && strings.HasPrefix(argTypes[i], "map[") {
			argNodeStr = "{}"
		}

		args = append(args, funcLit(argTypes[i], argNodeStr))
	}

	var retVarNames []string
	if len(retTypes) > 0 {
		for i := range retTypes {
			retVarNames = append(retVarNames, retVar(node.Position, i))
		}

		args = append(args, retFunc(retVarNames, retTypes))
	}

	return args, retVarNames, nil
}
