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
	paramsStr, err := params(node.Params)
	if err != nil {
		return "", err
	}

	for _, param := range node.Params {
		typeStr, err := type_(param.Type)
		if err != nil {
			return "", err
		}
		ctx.varTypes[param.Name] = typeStr
	}

	blockStr, err := block(ctx, node.Body, 1)
	if err != nil {
		return "", err
	}

	if node.Result == nil {
		return fmt.Sprintf(
			"func %s(%s) %s",
			node.Name,
			paramsStr,
			blockStr,
		), nil
	}

	resultStr, err := type_(node.Result)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"func %s(%s) %s %s",
		node.Name,
		paramsStr,
		resultStr,
		blockStr,
	), nil
}

func params(node []*ParamNode) (string, error) {
	res := ""

	for idx, paramNode := range node {
		typeStr, err := type_(paramNode.Type)
		if err != nil {
			return "", err
		}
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
	res := "{\n"

	for _, stmtNode := range node.Stmts {
		stmtStr, err := stmt(ctx, stmtNode)
		if err != nil {
			return "", err
		}
		res += indent(depth) + stmtStr + "\n"
	}

	res += "}\n"

	return res, nil
}

func stmt(ctx *TranspileContext, node StmtNode) (string, error) {
	switch stmtNode := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *stmtNode)
	case *ShortVarDeclNode:
		return shortVarDecl(ctx, *stmtNode)
	case *ExprStmtNode:
		exprStr, _, err := expr(ctx, stmtNode.X)
		return exprStr, err
	case *GoStmtNode:
		return "", nil
	case *SendStmtNode:
		return "", nil
	case *AssignStmtNode:
		return assign(ctx, *stmtNode)
	case *IfStmtNode:
		return "", nil
	case *ForStmtNode:
		return "", nil
	case *SwitchStmtNode:
		return "", nil
	case *SelectStmtNode:
		return "", nil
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
	if node.Init == nil {
		return "", nil
	}

	initStr, _, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}
	typeStr, err := type_(node.Type)
	if err != nil {
		return "", err
	}
	ctx.varTypes[node.Name] = typeStr
	return fmt.Sprintf(
		"ctx.SetVar(\"%s\", (%s))", node.Name, initStr,
	), nil
}

func shortVarDecl(ctx *TranspileContext, node ShortVarDeclNode) (string, error) {
	initStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}
	if initType != "" {
		ctx.varTypes[node.Name] = initType
	}
	return fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", node.Name, initStr), nil
}

func assign(ctx *TranspileContext, node AssignStmtNode) (string, error) {
	rhsStr, rhsType, err := expr(ctx, node.Rhs)
	if err != nil {
		return "", err
	}
	if rhsType != "" {
		ctx.varTypes[node.Lhs] = rhsType
	}
	return fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", node.Lhs, rhsStr), nil
}

func return_(ctx *TranspileContext, node ReturnStmtNode) (string, error) {
	resultStr, _, err := expr(ctx, node.Result)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("return (%s)", resultStr), nil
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
		return "", "", nil
	case *CallExprNode:
		return "", "", &TranspileError{
			Message: "function call not implemented",
			Node:    node,
		}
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
	varType, exists := ctx.varTypes[node.Name]
	if !exists {
		return fmt.Sprintf("ctx.GetVar(\"%s\")", node.Name), "", nil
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
