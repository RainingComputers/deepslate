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

func bodyWrap(stmts []string, depth int, label string, line int) string {
	var result string
	if label != "" {
		result = bodyLabelStartWrap(label, line)
	} else {
		result = fmt.Sprintf("ds.body(%d,\n", line)
	}

	for i, stmt := range stmts {
		if i == len(stmts)-1 {
			result += stmt + ")"
		} else {
			result += stmt + ",\n"
		}
	}

	return result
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

func dictType(keyType, valType string) string {
	return fmt.Sprintf("dict[%s,%s]", keyType, valType)
}

func dict(entries []string) string {
	return "{" + strings.Join(entries, ", ") + "}"
}

func emptyDict() string {
	return "{}"
}

func isList(typ string) bool {
	return strings.HasPrefix(typ, "list[")
}

func isDict(typ string) bool {
	return strings.HasPrefix(typ, "dict[")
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

func bytesLit(value string) string {
	return fmt.Sprintf("b\"%s\"", value)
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

func bodyLabelStartWrap(label string, line int) string {
	return fmt.Sprintf("ds.body_labeled(%d, \"%s\",\n", line, label)
}

func syncWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.sync(%d, lambda ctx: %s)", line, stmt)
}

func retWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.ret(%d, lambda ctx: %s)", line, stmt)
}

func impureWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.impure_block(%d, lambda ctx: %s)", line, stmt)
}

func ifWrap(cond string, yes string, no string, line int) string {
	return fmt.Sprintf(
		"ds.if_(%d, lambda ctx: %s, %s, %s)",
		line,
		cond,
		yes,
		no,
	)
}

func funcCallBlock(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s.impl(%s)", funcName, argsStr)
}

func funcCallPure(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s(%s)", funcName, argsStr)
}

func funcCallImpure(
	funcName string,
	args []string,
	retVarName string,
	line int,
) string {
	callStr := funcCallPure(funcName, args)

	var stmt string
	if retVarName != "" {
		stmt = setVar(retVarName, callStr)
	} else {
		stmt = callStr
	}

	return impureWrap(stmt, line)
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

func emptyBody(line int) string {
	return fmt.Sprintf("ds.body(%d, ds.pass_block(%d))", line, line)
}

func gotoWrap(name string, line int) string {
	return fmt.Sprintf("ds.goto(%d, \"%s\")", line, name)
}

func rangeElemType(node ForStmtNode, type_ string) (string, error) {
	switch {
	case isList(type_):
		return type_[5 : len(type_)-1], nil

	case isDict(type_):
		inner := type_[5 : len(type_)-1]
		key, _, found := strings.Cut(inner, ",")
		if !found {
			return inner, nil
		}

		return key, nil
	}

	return "", &transpilers.TranspileError{
		Message: fmt.Sprintf("type %s cannot be used for range", type_),
		Node:    &node,
	}
}

func notSameType(lhs string, rhs string) bool {
	if lhs == rhs || rhs == "any" {
		return false
	}

	if lhs == "list" && isList(rhs) {
		return false
	}

	if lhs == "dict" && isDict(rhs) {
		return false
	}

	return true
}

func argsListImpure(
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

		if notSameType(argType, argTypes[i]) {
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

		args = append(args, argNodeStr)
	}

	var retVarName string
	if retType != "" {
		retVarName = retVar(node.Position, 0)
	}

	return args, retVarName, nil
}

func argsListBlock(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
	retType string,
) ([]string, string, error) {
	args, retVarName, err := argsListImpure(
		ctx, argNodes, argTypes, funcName, node, retType,
	)
	if err != nil {
		return nil, "", err
	}

	var funcLitArgs []string
	for _, arg := range args {
		funcLitArgs = append(funcLitArgs, funcLit(arg))
	}

	if retType != "" {
		funcLitArgs = append(funcLitArgs, retFunc(retVarName))
	}

	return funcLitArgs, retVarName, nil
}

func argsListPure(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
) ([]string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, &transpilers.TranspileError{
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
			return nil, err
		}

		if notSameType(argType, argTypes[i]) {
			return nil, &transpilers.TranspileError{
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

		args = append(args, argNodeStr)
	}

	return args, nil
}
