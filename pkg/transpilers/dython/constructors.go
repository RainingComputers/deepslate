package dython

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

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
	res += indent(depth-1) + ")"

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

func funcLit(body string) string {
	return fmt.Sprintf("lambda ctx: %s", body)
}

func retFunc(varName string) string {
	return fmt.Sprintf(
		"lambda ctx, value: (%s)",
		setVar(varName, "value"),
	)
}

func dupherImport() string {
	return "from deepslate import blocks as ds\n"
}

func flowFunc(name, params, body, source string) string {
	return fmt.Sprintf(
		"def %s(%s) -> ds.ProgramBlock:\n    return ds.program(%s, %s)\n",
		name,
		params,
		body,
		strconv.Quote(source),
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
		"ds.if_(lambda ctx: %s, %s, %s)",
		cond,
		yes,
		no,
	)
}

func funcCall(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("ds.%s(%s)", funcName, argsStr)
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

func isinstanceCondn(value, typ string) string {
	return fmt.Sprintf("isinstance(%s, %s)", value, typ)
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
	retType string,
) ([]string, string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, "", &transpilers.TranspileError{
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
			return nil, "", err
		}

		if argType != "None" && argType != argTypes[i] {
			return nil, "", &transpilers.TranspileError{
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

		args = append(args, funcLit(argNodeStr))
	}

	var retVarName string
	if retType != "" {
		retVarName = retVar(node.Position, 0)
		args = append(args, retFunc(retVarName))
	}

	return args, retVarName, nil
}
