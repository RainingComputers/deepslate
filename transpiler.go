package dupher

import (
	"fmt"
	"strings"
)

type TranspileContext struct {
	varTypes map[string]string
}

func newTranspileContext() *TranspileContext {
	return &TranspileContext{
		varTypes: make(map[string]string),
	}
}

func transpile(node ProgramNode) (string, error) {
	ctx := newTranspileContext()
	program := packageDecl(*node.PackageDecl)

	for _, importNode := range node.Imports {
		program += imports(importNode)
	}

	for _, declNode := range node.Decls {
		declStr, err := decl(ctx, declNode, 0)
		if err != nil {
			return "", err
		}

		program += declStr
	}

	return program, nil
}

func packageDecl(node PackageDeclNode) string {
	return fmt.Sprintf("package %s\n", node.Name)
}

func imports(node ImportDeclNode) string {
	line := "import (\n"

	for _, spec := range node.Specs {
		line += fmt.Sprintf("\t\"%s\"\n", spec)
	}

	line += ")\n"

	return line
}

func decl(ctx *TranspileContext, node DeclNode, depth int) (string, error) {
	switch declNode := node.(type) {
	case *FuncDeclNode:
		return funcDecl(ctx, *declNode)
	default:
		return "", &TranspileError{
			Message: "unexpected DeclNode type",
			Node:    node,
		}
	}
}

func funcDecl(ctx *TranspileContext, node FuncDeclNode) (string, error) {
	paramsStr, err := params(ctx, node.Params)
	if err != nil {
		return "", err
	}

	bodyStr, err := block(ctx, node.Body, 2)
	if err != nil {
		return "", err
	}

	if node.Result != nil {
		_, err = type_(node.Result)
		if err != nil {
			return "", err
		}
	}

	return fmt.Sprintf(
		"func %s(%s) ProgramBlock {\n\treturn Program(%s)\n}\n",
		node.Name,
		paramsStr,
		bodyStr,
	), nil
}

func params(ctx *TranspileContext, node []*ParamNode) (string, error) {
	res := ""

	for idx, paramNode := range node {
		typeStr, err := type_(paramNode.Type)
		if err != nil {
			return "", err
		}

		ctx.varTypes[paramNode.Name] = typeStr

		if idx < len(node)-1 {
			res += fmt.Sprintf("%s %s, ", paramNode.Name, typeStr)
		} else {
			res += fmt.Sprintf("%s %s", paramNode.Name, typeStr)
		}
	}

	return res, nil
}

func type_(node TypeNode) (string, error) {
	switch typeNode := node.(type) {
	case *BasicTypeNode:
		return typeNode.Name, nil
	case *ChanTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("chan %s", elemType), nil
	case *SliceTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("[]%s", elemType), nil
	case *UserTypeNode:
		return typeNode.Name, nil
	case nil:
		return "", nil
	default:
		return "", &TranspileError{
			Message: "unexpected TypeNode type",
			Node:    node,
		}
	}
}

func block(ctx *TranspileContext, node *BlockNode, depth int) (string, error) {
	var stmts []string

	for _, stmtNode := range node.Stmts {
		stmtStr, err := stmt(ctx, stmtNode, depth)
		if err != nil {
			return "", err
		}

		if stmtStr == "" {
			continue
		}

		stmts = append(stmts, fmt.Sprintf("%s%s", indent(depth), stmtStr))
	}

	if len(stmts) == 0 {
		return "Body{}", nil
	}

	res := "Body{\n"
	for _, stmt := range stmts {
		res += stmt + ",\n"
	}
	res += indent(depth-1) + "}"

	return res, nil
}

func stmt(ctx *TranspileContext, node StmtNode, depth int) (string, error) {
	switch stmtNode := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *stmtNode)
	case *ShortVarDeclNode:
		return shortVarDecl(ctx, *stmtNode)
	case *ExprStmtNode:
		exprStr, stmtType, err := expr(ctx, stmtNode.X)
		if stmtType != "" {
			return "", &TranspileError{
				Message: "unused value from expression",
				Node:    stmtNode,
			}
		}
		return exprStr, err
	case *GoStmtNode:
		return "", &TranspileError{
			Message: "spawning tasks not implemented",
			Node:    node,
		}
	case *SendStmtNode:
		return "", &TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *AssignStmtNode:
		return assign(ctx, *stmtNode)
	case *IfStmtNode:
		return "", &TranspileError{
			Message: "if not implemented",
			Node:    node,
		}
	case *ForStmtNode:
		return "", &TranspileError{
			Message: "loops not implemented",
			Node:    node,
		}
	case *SwitchStmtNode:
		return "", &TranspileError{
			Message: "switch not implemented",
			Node:    node,
		}
	case *SelectStmtNode:
		return "", &TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *ReturnStmtNode:
		return return_(ctx, *stmtNode)
	default:
		return "", &TranspileError{
			Message: "unexpected StmtNode type",
			Node:    node,
		}
	}
}

func varDecl(ctx *TranspileContext, node VarDeclNode) (string, error) {
	typeStr, err := type_(node.Type)
	if err != nil {
		return "", err
	}

	ctx.varTypes[node.Name] = typeStr

	if node.Init == nil {
		return "", nil
	}

	initStr, _, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}

	return syncWrap(fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", node.Name, initStr)), nil
}

func shortVarDecl(ctx *TranspileContext, node ShortVarDeclNode) (string, error) {
	initStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}

	if initType == "" {
		return "", &TranspileError{
			Message: "assignment lhs has no value to return",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Name] = initType

	return syncWrap(fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", node.Name, initStr)), nil
}

func assign(ctx *TranspileContext, node AssignStmtNode) (string, error) {
	rhsStr, rhsType, err := expr(ctx, node.Rhs)
	if err != nil {
		return "", err
	}

	if rhsType == "" {
		return "", &TranspileError{
			Message: "assignment lhs has no value to return",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Lhs] = rhsType

	return syncWrap(fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", node.Lhs, rhsStr)), nil
}

func return_(ctx *TranspileContext, node ReturnStmtNode) (string, error) {
	resultStr, _, err := expr(ctx, node.Result)
	if err != nil {
		return "", err
	}

	return syncWrap(fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", "__return__", resultStr)), nil
}

func expr(ctx *TranspileContext, node ExprNode) (string, string, error) {
	switch exprNode := node.(type) {
	case *IdentNode:
		return ident(ctx, *exprNode)
	case *BasicLitNode:
		return basicLiteral(*exprNode)
	case *BinaryExprNode:
		return binaryExpr(ctx, *exprNode)
	case *UnaryExprNode:
		return unaryExpr(ctx, *exprNode)
	case *ChanRecvNode:
		return "", "", &TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *CallExprNode:
		return callExpr(ctx, *exprNode)
	case *ChanExprNode:
		return chanExpr(ctx, *exprNode)
	case *SliceLiteralNode:
		return sliceLiteral(ctx, *exprNode)
	default:
		return "", "", &TranspileError{
			Message: "unexpected ExprNode type",
			Node:    node,
		}
	}
}

func ident(ctx *TranspileContext, node IdentNode) (string, string, error) {
	if node.Name == "nil" {
		return "nil", "", nil
	}

	varType, exists := ctx.varTypes[node.Name]
	if !exists {
		return "", "", &TranspileError{
			Message: "assignment lhs has no value to return",
			Node:    &node,
		}
	}

	return fmt.Sprintf("ctx.GetVar(\"%s\").(%s)", node.Name, varType), varType, nil
}

func basicLiteral(node BasicLitNode) (string, string, error) {
	var litType string
	switch node.Kind {
	case STRING:
		litType = "string"
		return fmt.Sprintf("\"%s\"", node.Value), litType, nil
	case INT:
		litType = "int"
	case FLOAT:
		litType = "float64"
	case BOOL:
		litType = "bool"
	default:
		litType = ""
	}

	return node.Value, litType, nil
}

func binaryExpr(ctx *TranspileContext, node BinaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	yStr, _, err := expr(ctx, node.Y)
	if err != nil {
		return "", "", err
	}

	var resultType string
	switch node.Op {
	case "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		resultType = "bool"
	default:
		resultType = xType
	}

	return fmt.Sprintf("((%s) %s (%s))", xStr, node.Op, yStr), resultType, nil
}

func unaryExpr(ctx *TranspileContext, node UnaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	var resultType string
	if node.Op == "!" {
		resultType = "bool"
	} else {
		resultType = xType
	}

	return fmt.Sprintf("(%s(%s))", node.Op, xStr), resultType, nil
}

func callExpr(ctx *TranspileContext, node CallExprNode) (string, string, error) {
	funcArgTypes := map[string][]string{
		"httpListen":  {"string", "string", "map[string]string", "[]byte"},
		"httpRequest": {"string", "string", "map[string]string", "[]byte"},
		"sleep":       {"string"},
	}

	funcTranspiledNames := map[string]string{
		"httpListen":  "HttpListen",
		"httpRequest": "HttpRequest",
		"sleep":       "Sleep",
	}

	argTypes, ok := funcArgTypes[node.Fun]
	if !ok {
		return "", "", &TranspileError{
			Message: fmt.Sprintf("unsupported function call: %s", node.Fun),
			Node:    &node,
		}
	}

	args, err := argsList(ctx, node.Args, argTypes, node.Fun, &node)
	if err != nil {
		return "", "", err
	}

	transpiledName := funcTranspiledNames[node.Fun]
	return funcWrap(transpiledName, args), "", nil
}

func chanExpr(ctx *TranspileContext, node ChanExprNode) (string, string, error) {
	typeStr, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	chanType := fmt.Sprintf("chan %s", typeStr)
	if node.Size == nil {
		return "ctx.CreateChannel()", chanType, nil
	}

	sizeStr, _, err := expr(ctx, node.Size)
	if err != nil {
		return "", "", err
	}

	return fmt.Sprintf("ctx.CreateChannel(%s)", sizeStr), chanType, nil
}

func sliceLiteral(ctx *TranspileContext, node SliceLiteralNode) (string, string, error) {
	typeStr, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	sliceType := fmt.Sprintf("[]%s", typeStr)
	res := fmt.Sprintf("[]%s{", typeStr)

	for idx, elemNode := range node.Elems {
		elemStr, _, err := expr(ctx, elemNode)
		if err != nil {
			return "", "", err
		}

		if idx < len(node.Elems)-1 {
			res += fmt.Sprintf("%s, ", elemStr)
		} else {
			res += elemStr
		}
	}

	res += "}"

	return res, sliceType, nil
}

func indent(depth int) string {
	return strings.Repeat("\t", depth)
}

func syncWrap(stmt string) string {
	return fmt.Sprintf("Sync(func(ctx Context) { %s })", stmt)
}

func funcWrap(funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s(%s)", funcName, argsStr)
}

func argsList(ctx *TranspileContext, argNodes []ExprNode, argTypes []string, funcName string, node *CallExprNode) ([]string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, &TranspileError{
			Message: fmt.Sprintf("%s requires %d argument(s)", funcName, len(argTypes)),
			Node:    node,
		}
	}

	var args []string
	for i, argNode := range argNodes {
		argStr, _, err := expr(ctx, argNode)
		if err != nil {
			return nil, err
		}

		args = append(args, fmt.Sprintf("func(ctx Context) %s { return %s }", argTypes[i], argStr))
	}

	return args, nil
}
