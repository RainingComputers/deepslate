package dupher

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

func bodyWrap(stmts []string, depth int, label string, line int) string {
	var result string
	if label != "" {
		result = bodyLabelStartWrap(label, line)
	} else {
		result = fmt.Sprintf("ds.Body(%d,\n", line)
	}

	for _, stmt := range stmts {
		result += stmt + ",\n"
	}
	result += indentStmt(depth-1, ")")

	return result
}

func label(position int) string {
	return fmt.Sprintf("__label_%d__", position)
}

func retVar(position int, idx int) string {
	return fmt.Sprintf("__return_%d_%d__", position, idx)
}

func sliceType(elemType string) string {
	return fmt.Sprintf("[]%s", elemType)
}

func mapType(keyType, valType string) string {
	return fmt.Sprintf("map[%s]%s", keyType, valType)
}

func mapLitPrefix(keyType, valType string) string {
	return fmt.Sprintf("map[%s]%s{", keyType, valType)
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
	return fmt.Sprintf("func(ctx ds.Context) %s { return %s }", returnType, body)
}

func retFunc(varNames []string, retTypes []string) string {
	params := []string{}
	setVars := []string{}

	for i, varName := range varNames {
		paramName := fmt.Sprintf("value%d", i)
		params = append(params, fmt.Sprintf("%s %s", paramName, retTypes[i]))
		setVars = append(setVars, setVar(varName, paramName))
	}

	return fmt.Sprintf(
		"func(ctx ds.Context, %s) { %s }",
		strings.Join(params, ", "),
		strings.Join(setVars, "; "),
	)
}

func package_(name string) string {
	return fmt.Sprintf("package %s\n", name)
}

func dupherImport(imports []ImportDeclNode) string {
	result := "import (\n\tds \"github.com/RainingComputers/deepslate/pkg\"\n"

	for _, importDecl := range imports {
		for _, spec := range importDecl.Specs {
			result += fmt.Sprintf("\t\"%s\"\n", spec.Path)
		}
	}

	result += ")\n"

	return result
}

func trimSpecSuffix(name string) string {
	return strings.TrimSuffix(name, "Spec")
}

func genericFuncName(name string, typeParam string) string {
	return fmt.Sprintf("%s[%s]", name, typeParam)
}

func flowFunc(name, params, body, source string) string {
	return fmt.Sprintf(
		"func %s(%s) ds.ProgramBlock {\n\treturn ds.Program(%s, %s)\n}\n",
		name,
		params,
		body,
		strconv.Quote(source),
	)
}

func param(name, typ string, hasComma bool) string {
	if hasComma {
		return fmt.Sprintf("%s %s, ", name, typ)
	}

	return fmt.Sprintf("%s %s", name, typ)
}

func indentStmt(depth int, stmt string) string {
	return fmt.Sprintf("%s%s", strings.Repeat("\t", depth), stmt)
}

func elemWithComma(elem string) string {
	return fmt.Sprintf("%s, ", elem)
}

func bodyLabelStartWrap(label string, line int) string {
	return fmt.Sprintf("ds.BodyLabeled(%d, \"%s\",\n", line, label)
}

func syncWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Sync(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func retWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Ret(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func impureWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Impure(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func ifWrap(cond string, yes string, no string, line int) string {
	return fmt.Sprintf(
		"ds.If(%d, func(ctx ds.Context) bool { return %s }, %s, %s)",
		line,
		cond,
		yes,
		no,
	)
}

func destructure(callStr string, count int) (string, []string) {
	destVars := make([]string, count)

	for i := range count {
		destVars[i] = fmt.Sprintf("r%d", i)
	}

	destStr := fmt.Sprintf(
		"%s := %s", strings.Join(destVars, ", "), callStr,
	)

	return destStr, destVars
}

func funcCallBlock(pkg string, funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")

	if pkg == "" {
		return fmt.Sprintf("%s(%s)", funcName, argsStr)
	}

	return fmt.Sprintf("%s.%s(%s)", pkg, funcName, argsStr)
}

func funcCallPure(pkg string, funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")

	if pkg == "" {
		return fmt.Sprintf("%s(%s)", funcName, argsStr)
	}

	return fmt.Sprintf("%s.%s(%s)", pkg, funcName, argsStr)
}

func funcCallImpure(
	pkg string,
	funcName string,
	args []string,
	retVarNames []string,
	line int,
) string {
	callStr := funcCallPure(pkg, funcName, args)

	if len(retVarNames) == 0 {
		return impureWrap(callStr, line)
	}

	if len(retVarNames) == 1 {
		stmt := setVar(retVarNames[0], callStr)
		return impureWrap(stmt, line)
	}

	destStr, destVars := destructure(callStr, len(retVarNames))

	var setVars []string
	for i, varName := range retVarNames {
		setVars = append(setVars, setVar(varName, destVars[i]))
	}

	stmt := destStr + "; " + strings.Join(setVars, "; ")

	return impureWrap(stmt, line)
}

func getVar(name string, typ string) string {
	if typ == "*string" {
		return fmt.Sprintf("ds.GetError(ctx, \"%s\")", name)
	}

	return fmt.Sprintf("ds.GetVar[%s](ctx, \"%s\")", typ, name)
}

func setVar(name string, value string) string {
	return fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", name, value)
}

func emptyBody(line int) string {
	return fmt.Sprintf("ds.Body(%d, ds.Pass(%d))", line, line)
}

func gotoWrap(name string, line int) string {
	return fmt.Sprintf("ds.Goto(%d, \"%s\")", line, name)
}

func isNilable(typ string) bool {
	return typ == "*string" ||
		strings.HasPrefix(typ, "[]") ||
		strings.HasPrefix(typ, "map[")
}

func rangeElemType(node ForStmtNode, type_ string) (string, error) {
	switch {
	case strings.HasPrefix(type_, "[]"):
		return type_[2:], nil

	case strings.HasPrefix(type_, "map["):
		inner := type_[4:]
		depth := 1

		for i, c := range inner {
			switch c {
			case '[':
				depth++
			case ']':
				depth--

				if depth == 0 {
					return inner[i+1:], nil
				}
			}
		}
	}

	return "", &transpilers.TranspileError{
		Message: fmt.Sprintf("type %s cannot be used for range", type_),
		Node:    &node,
	}
}

func notSameType(lhs, rhs string) bool {
	if lhs == rhs || rhs == "any" || (lhs == "nil" && isNilable(rhs)) {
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
	retTypes []string,
) ([]string, []string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, nil, &transpilers.TranspileError{
			Message: fmt.Sprintf("%s requires %d argument(s)", funcName, len(argTypes)),
			Node:    &node,
		}
	}

	var args []string
	for i, argNode := range argNodes {
		argNodeStr, argType, err := expr(ctx, argNode)
		if err != nil {
			return nil, nil, err
		}

		if notSameType(argType, argTypes[i]) {
			return nil, nil, &transpilers.TranspileError{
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

	var retVarNames []string
	for i := range retTypes {
		retVarNames = append(retVarNames, retVar(node.Position, i))
	}

	return args, retVarNames, nil
}

func argsListBlock(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
	retTypes []string,
) ([]string, []string, error) {
	args, retVarNames, err := argsListImpure(
		ctx, argNodes, argTypes, funcName, node, retTypes,
	)
	if err != nil {
		return nil, nil, err
	}

	var funcLitArgs []string
	for i, arg := range args {
		funcLitArgs = append(funcLitArgs, funcLit(argTypes[i], arg))
	}

	if len(retTypes) > 0 {
		funcLitArgs = append(funcLitArgs, retFunc(retVarNames, retTypes))
	}

	return funcLitArgs, retVarNames, nil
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
			Message: fmt.Sprintf("%s requires %d argument(s)", funcName, len(argTypes)),
			Node:    &node,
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
