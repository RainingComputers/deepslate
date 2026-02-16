package dupher

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

func bodyWrap(stmts []string, depth int, label string, line int) string {
	var res string
	if label != "" {
		res = bodyLabelStartWrap(label, line)
	} else {
		res = fmt.Sprintf("ds.Body(%d,\n", line)
	}

	for _, stmt := range stmts {
		res += stmt + ",\n"
	}
	res += indentStmt(depth-1, ")")

	return res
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

func tupleType(types []string) string {
	return strings.Join(types, ",")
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
	res := "import (\n\tds \"github.com/RainingComputers/deepslate/pkg\"\n"

	for _, importDecl := range imports {
		for _, spec := range importDecl.Specs {
			res += fmt.Sprintf("\t\"%s\"\n", spec.Path)
		}
	}

	res += ")\n"

	return res
}

func trimSpecSuffix(name string) string {
	return strings.TrimSuffix(name, "Spec")
}

func implFuncName(name string) string {
	return name + "Impl"
}

func genericImplFuncName(name string, typeParam string) string {
	return fmt.Sprintf("%sImpl[%s]", name, typeParam)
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

func ifWrap(cond string, yes string, no string, line int) string {
	return fmt.Sprintf(
		"ds.If(%d, func(ctx ds.Context) bool { return %s }, %s, %s)",
		line,
		cond,
		yes,
		no,
	)
}

func funcCall(pkg string, funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s.%s(%s)", pkg, funcName, argsStr)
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

func notSameType(lhs, rhs string) bool {
	return lhs != "nil" && rhs != "any" && lhs != rhs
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
