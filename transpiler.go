package dupher

import (
	"fmt"
	"strings"
)

type transpileContext struct {
	varTypes map[string]string
	retType  string
}

func Transpile(node ProgramNode) (string, error) {
	ctx := transpileContext{
		varTypes: make(map[string]string),
	}

	program := packageDecl(*node.PackageDecl)

	for _, importNode := range node.Imports {
		program += imports(importNode)
	}

	for _, declNode := range node.Decls {
		declNodeStr, err := decl(ctx, declNode)
		if err != nil {
			return "", err
		}

		program += declNodeStr
	}

	return program, nil
}

func packageDecl(node PackageDeclNode) string {
	return fmt.Sprintf("package %s\n", node.Name)
}

func imports(node ImportDeclNode) string {
	res := "import (\n"

	for _, spec := range node.Specs {
		res += fmt.Sprintf("\t\"%s\"\n", spec)
	}

	res += ")\n"

	return res
}

func decl(ctx transpileContext, node DeclNode) (string, error) {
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

func funcDecl(ctx transpileContext, node FuncDeclNode) (string, error) {
	paramsNodeStr, err := params(ctx, node.Params)
	if err != nil {
		return "", err
	}

	bodyNodeStr, err := block(ctx, node.Body, 2)
	if err != nil {
		return "", err
	}

	if node.Result != nil {
		retType, err := type_(node.Result)
		if err != nil {
			return "", err
		}

		ctx.retType = retType
	}

	return fmt.Sprintf(
		"func %s(%s) ProgramBlock {\n\treturn Program(%s)\n}\n",
		node.Name,
		paramsNodeStr,
		bodyNodeStr,
	), nil
}

func params(ctx transpileContext, node []ParamNode) (string, error) {
	res := ""

	for idx, paramNode := range node {
		paramType, err := type_(paramNode.Type)
		if err != nil {
			return "", err
		}

		ctx.varTypes[paramNode.Name] = paramType

		if idx < len(node)-1 {
			res += fmt.Sprintf("%s %s, ", paramNode.Name, paramType)
		} else {
			res += fmt.Sprintf("%s %s", paramNode.Name, paramType)
		}
	}

	return res, nil
}

func type_(node TypeNode) (string, error) {
	switch typeNode := node.(type) {
	case *BasicTypeNode:
		return typeNode.Name, nil
	case *ChanTypeNode:
		return "", &TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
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

func block(ctx transpileContext, node BlockNode, depth int) (string, error) {
	return blockWrap(ctx, node, depth, nil, nil, "")
}

func blockWrap(ctx transpileContext, node BlockNode, depth int, before []string, after []string, label string) (string, error) {
	stmtStrs, err := stmts(ctx, node, depth)
	if err != nil {
		return "", err
	}

	allStmts := make([]string, 0, len(before)+len(stmtStrs)+len(after))

	for _, stmt := range before {
		allStmts = append(allStmts, indent(depth)+stmt)
	}
	allStmts = append(allStmts, stmtStrs...)
	for _, stmt := range after {
		allStmts = append(allStmts, indent(depth)+stmt)
	}

	if len(allStmts) == 0 {
		return emptyBody(), nil
	}

	var res string
	if label != "" {
		res = fmt.Sprintf("BodyLabeled(\"%s\",\n", label)
	} else {
		res = "Body(\n"
	}

	for _, stmt := range allStmts {
		res += stmt + ",\n"
	}
	res += indent(depth-1) + ")"

	return res, nil
}

func stmts(ctx transpileContext, node BlockNode, depth int) ([]string, error) {
	var result []string

	for _, stmtNode := range node.Stmts {
		stmtNodeStr, err := stmt(ctx, stmtNode, depth)
		if err != nil {
			return nil, err
		}

		if stmtNodeStr == "" {
			continue
		}

		result = append(result, fmt.Sprintf("%s%s", indent(depth), stmtNodeStr))
	}

	return result, nil
}

func stmt(ctx transpileContext, node StmtNode, depth int) (string, error) {
	switch stmtNode := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *stmtNode)
	case *ShortVarDeclNode:
		return shortVarDecl(ctx, *stmtNode)
	case *ExprStmtNode:
		exprStr, _, err := expr(ctx, stmtNode.X)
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
		return ifStmt(ctx, *stmtNode, depth)
	case *ForStmtNode:
		return forStmt(ctx, *stmtNode, depth)
	case *SwitchStmtNode:
		return switchStmt(ctx, *stmtNode, depth)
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

func varDecl(ctx transpileContext, node VarDeclNode) (string, error) {
	varType, err := type_(node.Type)
	if err != nil {
		return "", err
	}

	ctx.varTypes[node.Name] = varType

	if node.Init == nil {
		return "", nil
	}

	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}

	if varType != initType {
		return "", &TranspileError{
			Message: fmt.Sprintf("type %s on lhs does not match with type %s on rhs", varType, initType),
			Node:    &node,
		}
	}

	return syncWrap(setVar(node.Name, initNodeStr)), nil
}

func shortVarDecl(ctx transpileContext, node ShortVarDeclNode) (string, error) {
	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return "", err
	}

	if initType == "" {
		return "", &TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Name] = initType

	return syncWrap(setVar(node.Name, initNodeStr)), nil
}

func assign(ctx transpileContext, node AssignStmtNode) (string, error) {
	rhsNodeStr, rhsType, err := expr(ctx, node.Rhs)
	if err != nil {
		return "", err
	}

	if rhsType == "" {
		return "", &TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Lhs] = rhsType

	return syncWrap(setVar(node.Lhs, rhsNodeStr)), nil
}

func return_(ctx transpileContext, node ReturnStmtNode) (string, error) {
	retNodeStr, retType, err := expr(ctx, node.Result)
	if err != nil {
		return "", err
	}

	if ctx.retType != "" && retType != ctx.retType {
		return "", &TranspileError{
			Message: fmt.Sprintf("type %s on return expression does not match with return type %s", retType, ctx.retType),
			Node:    node.Result,
		}
	}

	return retWrap(setVar("__return__", retNodeStr)), nil
}

func ifStmt(ctx transpileContext, node IfStmtNode, depth int) (string, error) {
	condNodeStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return "", err
	}

	if condType != "bool" {
		return "", &TranspileError{
			Message: fmt.Sprintf("if condition must be bool, got %s", condType),
			Node:    &node,
		}
	}

	yesBodyStr, err := block(ctx, node.Then, depth+1)
	if err != nil {
		return "", err
	}

	var noBodyStr string
	if node.Else == nil {
		noBodyStr = emptyBody()
	} else {
		noBodyStr, err = block(ctx, *node.Else, depth+1)
		if err != nil {
			return "", err
		}
	}

	return ifWrap(condNodeStr, yesBodyStr, noBodyStr), nil
}

func switchStmt(ctx transpileContext, node SwitchStmtNode, depth int) (string, error) {
	tagNodeStr, tagType, err := expr(ctx, node.Tag)
	if err != nil {
		return "", err
	}

	var defaultNode *BlockNode
	var caseNodes []*CaseClauseNode

	for _, caseNode := range node.Cases {
		if caseNode.Default {
			defaultNode = &BlockNode{Stmts: caseNode.Body, Position: caseNode.Position}
		} else {
			caseNodes = append(caseNodes, &caseNode)
		}
	}

	var defaultNodeStr string
	if defaultNode != nil {
		defaultNodeStr, err = block(ctx, *defaultNode, depth+len(caseNodes))
		if err != nil {
			return "", err
		}
	} else {
		defaultNodeStr = emptyBody()
	}

	res := ""

	for i := len(caseNodes) - 1; i >= 0; i-- {
		caseNode := caseNodes[i]

		caseExprNodeStr, caseExprType, err := expr(ctx, caseNode.X)
		if err != nil {
			return "", err
		}

		if caseExprType != tagType {
			return "", &TranspileError{
				Message: fmt.Sprintf("case value type %s does not match switch tag type %s", caseExprType, tagType),
				Node:    caseNode,
			}
		}

		condStr := fmt.Sprintf("((%s) == (%s))", tagNodeStr, caseExprNodeStr)

		yesBodyStr, err := block(ctx, BlockNode{Stmts: caseNode.Body, Position: caseNode.Position}, depth+i+1)
		if err != nil {
			return "", err
		}

		var noBodyStr string
		if i == len(caseNodes)-1 {
			noBodyStr = defaultNodeStr
		} else {
			noBodyStr = "Body(\n" + indent(depth+1) + res + ",\n" + indent(depth) + ")"
		}

		res = ifWrap(condStr, yesBodyStr, noBodyStr)
	}

	return res, nil
}

func forStmt(ctx transpileContext, node ForStmtNode, depth int) (string, error) {
	if node.Range != nil {
		return forRangeStmt(ctx, node, depth)
	} else if node.Cond != nil {
		return forExprStmt(ctx, node, depth)
	} else {
		return forEverStmt(ctx, node, depth)
	}
}

func forEverStmt(ctx transpileContext, node ForStmtNode, depth int) (string, error) {
	labelName := fmt.Sprintf("__label_%d__", node.Position)
	after := []string{gotoWrap(labelName)}

	return blockWrap(ctx, node.Body, depth+2, nil, after, labelName)
}

func forExprStmt(ctx transpileContext, node ForStmtNode, depth int) (string, error) {
	labelName := fmt.Sprintf("__label_%d__", node.Position)

	condNodeStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return "", err
	}

	if condType != "bool" {
		return "", &TranspileError{
			Message: fmt.Sprintf("for condition must be bool, got %s", condType),
			Node:    &node,
		}
	}

	after := []string{gotoWrap(labelName)}
	loopBodyStr, err := blockWrap(ctx, node.Body, depth+2, nil, after, "")
	if err != nil {
		return "", err
	}

	ifStmt := ifWrap(condNodeStr, loopBodyStr, emptyBody())
	before := []string{ifStmt}
	return blockWrap(ctx, BlockNode{}, depth+1, before, nil, labelName)
}

func forRangeStmt(ctx transpileContext, node ForStmtNode, depth int) (string, error) {
	counterName := fmt.Sprintf("__counter_%d__", node.Position)
	labelName := fmt.Sprintf("__label_%d__", node.Position)

	rangeExprNodeStr, rangeExprType, err := expr(ctx, node.Range.X)
	if err != nil {
		return "", err
	}

	elemType, err := rangeElemType(node, rangeExprType)
	if err != nil {
		return "", err
	}

	ctx.varTypes[counterName] = "int"
	ctx.varTypes[node.Range.Key] = "int"
	if node.Range.Value != nil {
		ctx.varTypes[*node.Range.Value] = elemType
	}

	before := []string{syncWrap(setVar(node.Range.Key, getVar(counterName, "int")))}
	if node.Range.Value != nil {
		indexExpr := fmt.Sprintf("%s[%s]", rangeExprNodeStr, getVar(counterName, "int"))
		before = append(before, syncWrap(setVar(*node.Range.Value, indexExpr)))
	}

	after := []string{
		syncWrap(setVar(counterName, fmt.Sprintf("(%s + 1)", getVar(counterName, "int")))),
		gotoWrap(labelName),
	}

	loopBodyStr, err := blockWrap(ctx, node.Body, depth+2, before, after, "")
	if err != nil {
		return "", err
	}

	condStr := fmt.Sprintf("(%s < len(%s))", getVar(counterName, "int"), rangeExprNodeStr)
	ifStmt := ifWrap(condStr, loopBodyStr, emptyBody())

	outerBefore := []string{
		syncWrap(setVar(counterName, "0")),
		ifStmt,
	}
	return blockWrap(ctx, BlockNode{}, depth+1, outerBefore, nil, labelName)
}

func rangeElemType(node ForStmtNode, type_ string) (string, error) {
	if strings.HasPrefix(type_, "[]") {
		return type_[2:], nil
	} else {
		return "", &TranspileError{
			Message: fmt.Sprintf("cannot range over type %s", type_),
			Node:    &node,
		}
	}
}

func expr(ctx transpileContext, node ExprNode) (string, string, error) {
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

func ident(ctx transpileContext, node IdentNode) (string, string, error) {
	if node.Name == "nil" {
		return "nil", "nil", nil
	}

	varType, exists := ctx.varTypes[node.Name]
	if !exists {
		return "", "", &TranspileError{
			Message: "symbol does not exist",
			Node:    &node,
		}
	}

	return getVar(node.Name, varType), varType, nil
}

func basicLiteral(node BasicLitNode) (string, string, error) {
	var litType string
	switch node.Kind {
	case LIT_STRING:
		litType = "string"
		return fmt.Sprintf("\"%s\"", node.Value), litType, nil
	case LIT_INT:
		litType = "int"
	case LIT_FLOAT:
		litType = "float64"
	case LIT_BOOL:
		litType = "bool"
	default:
		return "", "", &TranspileError{Message: "unknown basic literal", Node: &node}
	}

	return node.Value, litType, nil
}

func binaryExpr(ctx transpileContext, node BinaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	yStr, yType, err := expr(ctx, node.Y)
	if err != nil {
		return "", "", err
	}

	if xType != yType {
		return "", "", &TranspileError{
			Message: fmt.Sprintf("type %s on lhs does not match with type %s on rhs", xType, yType),
			Node:    &node,
		}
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

func unaryExpr(ctx transpileContext, node UnaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	if node.Op == "!" && xType != "bool" {
		return "", "", &TranspileError{
			Message: "operator only allowed on bool type",
			Node:    &node,
		}
	}

	return fmt.Sprintf("(%s(%s))", node.Op, xStr), xType, nil
}

func callExpr(ctx transpileContext, node CallExprNode) (string, string, error) {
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

	args, err := argsList(ctx, node.Args, argTypes, node.Fun, node)
	if err != nil {
		return "", "", err
	}

	transpiledName := funcTranspiledNames[node.Fun]
	return funcWrap(transpiledName, args), "", nil
}

func chanExpr(ctx transpileContext, node ChanExprNode) (string, string, error) {
	return "", "", &TranspileError{Message: "channels not implemented", Node: &node}
}

func sliceLiteral(ctx transpileContext, node SliceLiteralNode) (string, string, error) {
	elemType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	sliceType := fmt.Sprintf("[]%s", elemType)

	res := fmt.Sprintf("[]%s{", elemType)

	for idx, elemNode := range node.Elems {
		elemNodeStr, elemExprType, err := expr(ctx, elemNode)
		if err != nil {
			return "", "", err
		}

		if elemExprType != elemType {
			return "", "", &TranspileError{
				Message: fmt.Sprintf("slice element type %s does not match slice type %s", elemExprType, elemType),
				Node:    &node,
			}
		}

		if idx < len(node.Elems)-1 {
			res += fmt.Sprintf("%s, ", elemNodeStr)
		} else {
			res += elemNodeStr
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

func retWrap(stmt string) string {
	return fmt.Sprintf("Ret(func(ctx Context) { %s })", stmt)
}

func ifWrap(cond string, yes string, no string) string {
	return fmt.Sprintf("If(func(ctx Context) bool { return %s }, %s, %s)", cond, yes, no)
}

func funcWrap(funcName string, args []string) string {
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

func argsList(ctx transpileContext, argNodes []ExprNode, argTypes []string, funcName string, node CallExprNode) ([]string, error) {
	if len(argNodes) != len(argTypes) {
		return nil, &TranspileError{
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

		if argType != "nil" && argType != argTypes[i] {
			return nil, &TranspileError{
				Message: fmt.Sprintf("%s argument %d expects type %s but got %s", funcName, i+1, argTypes[i], argType),
				Node:    &node,
			}
		}

		args = append(args, fmt.Sprintf("func(ctx Context) %s { return %s }", argTypes[i], argNodeStr))
	}

	return args, nil
}
