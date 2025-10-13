package dupher

import (
	"fmt"
	"strings"
)

func indent(depth int) string {
	return strings.Repeat("\t", depth)
}

func bodyWrap(stmts []string, depth int, label string) string {
	var res string
	if label != "" {
		res = bodyLabelStartWrap(label)
	} else {
		res = "Body(\n"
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

func retVar(position int) string {
	return fmt.Sprintf("__return_%d__", position)
}

func sliceType(elemType string) string {
	return fmt.Sprintf("[]%s", elemType)
}

func binaryOp(left, op, right string) string {
	return fmt.Sprintf("((%s) %s (%s))", left, op, right)
}

func unaryOp(op, operand string) string {
	return fmt.Sprintf("(%s(%s))", op, operand)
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

func sliceLitPrefix(elemType string) string {
	return fmt.Sprintf("[]%s{", elemType)
}

func funcLit(returnType, body string) string {
	return fmt.Sprintf("func(ctx Context) %s { return %s }", returnType, body)
}

func retFunc(varName, retType string) string {
	return fmt.Sprintf(
		"func(ctx Context, value %s) { %s }",
		retType,
		setVar(varName, "value"),
	)
}

func package_(name string) string {
	return fmt.Sprintf("package %s\n", name)
}

func importSpec(spec string) string {
	return fmt.Sprintf("\t\"%s\"\n", spec)
}

func flowFunc(name, params, body string) string {
	return fmt.Sprintf(
		"func %s(%s) ProgramBlock {\n\treturn Program(%s)\n}\n",
		name,
		params,
		body,
	)
}

func param(name, typ string, hasComma bool) string {
	if hasComma {
		return fmt.Sprintf("%s %s, ", name, typ)
	}
	return fmt.Sprintf("%s %s", name, typ)
}

func indentStmt(depth int, stmt string) string {
	return fmt.Sprintf("%s%s", indent(depth), stmt)
}

func elemWithComma(elem string) string {
	return fmt.Sprintf("%s, ", elem)
}

func bodyLabelStartWrap(label string) string {
	return fmt.Sprintf("BodyLabeled(\"%s\",\n", label)
}

func syncWrap(stmt string) string {
	return fmt.Sprintf("Sync(func(ctx Context) { %s })", stmt)
}

func retWrap(stmt string) string {
	return fmt.Sprintf("Ret(func(ctx Context) { %s })", stmt)
}

func ifWrap(cond string, yes string, no string) string {
	return fmt.Sprintf("If(func(ctx Context) bool { return %s }, %s, %s)", cond, yes, no)
}

func funcCall(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s(%s)", funcName, argsStr)
}

func getVar(name string, typ string) string {
	return fmt.Sprintf("ctx.GetVar(\"%s\").(%s)", name, typ)
}

func setVar(name string, value string) string {
	return fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", name, value)
}

func emptyBody() string {
	return "Body(Pass())"
}

func gotoWrap(name string) string {
	return fmt.Sprintf("Goto(\"%s\")", name)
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
		return nil, "", &TranspileError{
			Message: fmt.Sprintf("%s requires %d argument(s)", funcName, len(argTypes)),
			Node:    &node,
		}
	}

	var args []string
	for i, argNode := range argNodes {
		argNodeStr, argType, err := expr(ctx, argNode)
		if err != nil {
			return nil, "", err
		}

		if argType != "nil" && argType != argTypes[i] {
			return nil, "", &TranspileError{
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

		args = append(args, funcLit(argTypes[i], argNodeStr))
	}

	retVarName := ""
	if retType != "" {
		retVarName = retVar(node.Position)
		args = append(args, retFunc(retVarName, retType))
	}

	return args, retVarName, nil
}
