package dupher

import (
	"fmt"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

type transpileContext struct {
	varTypes map[string]string
	retType  string
	stmts    []string
}

func Transpile(node ProgramNode, source string) (string, error) {
	program := packageDecl(*node.PackageDecl)

	if len(node.Decls) > 0 {
		program += dupherImport()
	}

	for _, declNode := range node.Decls {
		declNodeStr, err := decl(declNode, source)
		if err != nil {
			return "", err
		}

		program += declNodeStr
	}

	return program, nil
}

func packageDecl(node PackageDeclNode) string {
	return package_(node.Name)
}

func decl(node DeclNode, source string) (string, error) {
	switch declNode := node.(type) {
	case *FuncDeclNode:
		return funcDecl(*declNode, source)
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected DeclNode type",
			Node:    node,
		}
	}
}

func funcDecl(node FuncDeclNode, source string) (string, error) {
	ctx := &transpileContext{
		varTypes: make(map[string]string),
	}

	paramsNodeStr, err := params(ctx, node.Params)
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

	bodyNodeStr, err := block(ctx, node.Body, 2)
	if err != nil {
		return "", err
	}

	funcName := trimSpecSuffix(node.Name)

	return flowFunc(funcName, paramsNodeStr, bodyNodeStr, source), nil
}

func params(ctx *transpileContext, node []ParamNode) (string, error) {
	res := ""

	for idx, paramNode := range node {
		paramType, err := type_(paramNode.Type)
		if err != nil {
			return "", err
		}

		ctx.varTypes[paramNode.Name] = paramType

		res += param(paramNode.Name, paramType, idx < len(node)-1)
	}

	return res, nil
}

func type_(node TypeNode) (string, error) {
	switch typeNode := node.(type) {
	case *BasicTypeNode:
		if typeNode.Name == "error" {
			return "*string", nil
		}

		return typeNode.Name, nil
	case *ChanTypeNode:
		return "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *SliceTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return sliceType(elemType), nil
	case *TupleTypeNode:
		var types []string
		for _, t := range typeNode.Types {
			typ, err := type_(t)
			if err != nil {
				return "", err
			}

			types = append(types, typ)
		}

		return tupleType(types), nil
	case *UserTypeNode:
		return typeNode.Name, nil
	case nil:
		return "", nil
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected TypeNode type",
			Node:    node,
		}
	}
}

func typesMatch(expected, actual string) bool {
	if expected == actual {
		return true
	}

	if actual == "nil" && strings.HasPrefix(expected, "*") {
		return true
	}

	return false
}

func block(ctx *transpileContext, node BlockNode, depth int) (string, error) {
	return blockWrap(ctx, node, depth, nil, nil, "", node.Line)
}

func blockWrap(
	ctx *transpileContext,
	node BlockNode,
	depth int,
	before []string,
	after []string,
	label string,
	line int,
) (string, error) {
	stmtStrs, err := stmts(ctx, node, depth)
	if err != nil {
		return "", err
	}

	allStmts := make([]string, 0, len(before)+len(stmtStrs)+len(after))

	for _, stmt := range before {
		allStmts = append(allStmts, indentStmt(depth, stmt))
	}
	allStmts = append(allStmts, stmtStrs...)
	for _, stmt := range after {
		allStmts = append(allStmts, indentStmt(depth, stmt))
	}

	if len(allStmts) == 0 {
		return emptyBody(line), nil
	}

	return bodyWrap(allStmts, depth, label, line), nil
}

func stmts(ctx *transpileContext, node BlockNode, depth int) ([]string, error) {
	var result []string

	for _, stmtNode := range node.Stmts {
		err := stmt(ctx, stmtNode, depth)
		if err != nil {
			return nil, err
		}

		for i := 0; i < len(ctx.stmts); i++ {
			result = append(result, indentStmt(depth, ctx.stmts[i]))
		}
		ctx.stmts = []string{}
	}

	return result, nil
}

func stmt(ctx *transpileContext, node StmtNode, depth int) error {
	switch stmtNode := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *stmtNode)
	case *ShortVarDeclNode:
		return shortVarDecl(ctx, *stmtNode)
	case *ExprStmtNode:
		exprStr, _, err := expr(ctx, stmtNode.X)
		if err != nil {
			return err
		}

		if exprStr != "" {
			ctx.stmts = append(ctx.stmts, exprStr)
		}
		return nil
	case *GoStmtNode:
		return &transpilers.TranspileError{
			Message: "spawning tasks not implemented",
			Node:    node,
		}
	case *SendStmtNode:
		return &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *AssignStmtNode:
		return assign(ctx, *stmtNode)
	case *AssignTupleStmtNode:
		return assignTuple(ctx, *stmtNode)
	case *ShortVarTupleDeclNode:
		return shortVarTupleDecl(ctx, *stmtNode)
	case *IfStmtNode:
		return ifStmt(ctx, *stmtNode, depth)
	case *ForStmtNode:
		return forStmt(ctx, *stmtNode, depth)
	case *SwitchStmtNode:
		return switchStmt(ctx, *stmtNode, depth)
	case *SelectStmtNode:
		return &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *ReturnStmtNode:
		return return_(ctx, *stmtNode)
	case *ReturnTupleStmtNode:
		return returnTuple(ctx, *stmtNode)
	case *AddTaskGroupStmtNode:
		return &transpilers.TranspileError{
			Message: "task groups not implemented",
			Node:    node,
		}
	case *DoneTaskGroupStmtNode:
		return &transpilers.TranspileError{
			Message: "task groups not implemented",
			Node:    node,
		}
	case *LockStmtNode:
		return &transpilers.TranspileError{
			Message: "locks not implemented",
			Node:    node,
		}
	case *UnlockStmtNode:
		return &transpilers.TranspileError{
			Message: "locks not implemented",
			Node:    node,
		}
	default:
		return &transpilers.TranspileError{
			Message: "unexpected StmtNode type",
			Node:    node,
		}
	}
}

func varDecl(ctx *transpileContext, node VarDeclNode) error {
	varType, err := type_(node.Type)
	if err != nil {
		return err
	}

	ctx.varTypes[node.Name] = varType

	if node.Init == nil {
		ctx.stmts = append(
			ctx.stmts,
			syncWrap(setVar(node.Name, zeroVal(varType)), node.Line),
		)
		return nil
	}

	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return err
	}

	if !typesMatch(varType, initType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				varType,
				initType,
			),
			Node: &node,
		}
	}

	ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Name, initNodeStr), node.Line))
	return nil
}

func zeroVal(typ string) string {
	switch typ {
	case "int":
		return "0"
	case "float64":
		return "0.0"
	case "string":
		return "\"\""
	case "bool":
		return "false"
	case "*string":
		return "(*string)(nil)"
	default:
		return "nil"
	}
}

func shortVarDecl(ctx *transpileContext, node ShortVarDeclNode) error {
	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return err
	}

	if initType == "" {
		return &transpilers.TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Name] = initType

	ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Name, initNodeStr), node.Line))
	return nil
}

func assign(ctx *transpileContext, node AssignStmtNode) error {
	rhsNodeStr, rhsType, err := expr(ctx, node.Rhs)
	if err != nil {
		return err
	}

	if rhsType == "" {
		return &transpilers.TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	ctx.varTypes[node.Lhs] = rhsType

	ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Lhs, rhsNodeStr), node.Line))
	return nil
}

func shortVarTupleDecl(
	ctx *transpileContext,
	node ShortVarTupleDeclNode,
) error {
	initNodeStr, initType, err := exprTuple(ctx, node.Init)
	if err != nil {
		return err
	}

	if len(initType) == 0 {
		return &transpilers.TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	if len(initType) != len(node.Names) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"values count %d on lhs does not match values count %d on rhs",
				len(node.Names),
				len(initType),
			),
			Node: &node,
		}
	}

	for i, name := range node.Names {
		ctx.varTypes[name] = initType[i]
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(name, initNodeStr[i]), node.Line))
	}

	return nil
}

func assignTuple(ctx *transpileContext, node AssignTupleStmtNode) error {
	rhsNodeStr, rhsType, err := exprTuple(ctx, node.Rhs)
	if err != nil {
		return err
	}

	if len(rhsType) == 0 {
		return &transpilers.TranspileError{
			Message: "rhs has no value",
			Node:    &node,
		}
	}

	if len(rhsType) != len(node.Lhs) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"values count %d on lhs does not match values count %d on rhs",
				len(node.Lhs),
				len(rhsType),
			),
			Node: &node,
		}
	}

	for i, name := range node.Lhs {
		ctx.varTypes[name] = rhsType[i]
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(name, rhsNodeStr[i]), node.Line))
	}

	return nil
}

func return_(ctx *transpileContext, node ReturnStmtNode) error {
	if node.Result == nil {
		if ctx.retType != "" {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"return without value in function with return type %s",
					ctx.retType,
				),
				Node: &node,
			}
		}

		ctx.stmts = append(ctx.stmts, retWrap("", node.Line))
		return nil
	}

	retNodeStr, retType, err := expr(ctx, node.Result)
	if err != nil {
		return err
	}

	if ctx.retType != "" && !typesMatch(ctx.retType, retType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on return expression does not match type %s for return",
				retType,
				ctx.retType,
			),
			Node: node.Result,
		}
	}

	ctx.stmts = append(ctx.stmts, retWrap(setVar("__return__", retNodeStr), node.Line))
	return nil
}

func returnTuple(ctx *transpileContext, node ReturnTupleStmtNode) error {
	var retNodeStrs []string
	var retTypes []string

	for _, resultNode := range node.Results {
		retNodeStr, retType, err := expr(ctx, resultNode)
		if err != nil {
			return err
		}

		retNodeStrs = append(retNodeStrs, retNodeStr)
		retTypes = append(retTypes, retType)
	}

	retType := strings.Join(retTypes, ",")
	if ctx.retType != "" && !typesMatch(ctx.retType, retType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on return expression does not match type %s for return",
				retType,
				ctx.retType,
			),
			Node: &node,
		}
	}

	for i, retExpr := range retNodeStrs {
		varName := fmt.Sprintf("__return_%d__", i)
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(varName, retExpr), node.Line))
	}

	return nil
}

func ifStmt(ctx *transpileContext, node IfStmtNode, depth int) error {
	condNodeStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return err
	}

	if condType != "bool" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on expression does not match expected type bool for conditions",
				condType,
			),
			Node: &node,
		}
	}

	yesBodyStr, err := block(ctx, node.Then, depth+1)
	if err != nil {
		return err
	}

	var noBodyStr string
	if node.Else == nil {
		noBodyStr = emptyBody(node.Line)
	} else {
		noBodyStr, err = block(ctx, *node.Else, depth+1)
		if err != nil {
			return err
		}
	}

	ctx.stmts = append(ctx.stmts, ifWrap(condNodeStr, yesBodyStr, noBodyStr, node.Line))
	return nil
}

func switchStmt(ctx *transpileContext, node SwitchStmtNode, depth int) error {
	tagNodeStr, tagType, err := expr(ctx, node.Tag)
	if err != nil {
		return err
	}

	var defaultNode *BlockNode
	var caseNodes []*CaseClauseNode
	for _, caseNode := range node.Cases {
		if caseNode.Default {
			defaultNode = &BlockNode{
				Stmts:    caseNode.Body,
				Position: caseNode.Position,
				Line:     caseNode.Line,
			}
		} else {
			caseNodes = append(caseNodes, &caseNode)
		}
	}

	var defaultNodeStr string
	if defaultNode != nil {
		defaultNodeStr, err = block(ctx, *defaultNode, depth+len(caseNodes))
		if err != nil {
			return err
		}
	} else {
		defaultNodeStr = emptyBody(node.Line)
	}

	res := ""

	for i := len(caseNodes) - 1; i >= 0; i-- {
		caseNode := caseNodes[i]

		caseExprNodeStr, caseExprType, err := expr(ctx, caseNode.X)
		if err != nil {
			return err
		}

		if caseExprType != tagType {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s for case does not match type %s on switch tag",
					caseExprType,
					tagType,
				),
				Node: caseNode,
			}
		}

		condStr := binaryOp(tagNodeStr, "==", caseExprNodeStr)

		yesBodyStr, err := block(
			ctx,
			BlockNode{
				Stmts:    caseNode.Body,
				Position: caseNode.Position,
				Line:     caseNode.Line,
			},
			depth+i+1,
		)
		if err != nil {
			return err
		}

		var noBodyStr string
		if i == len(caseNodes)-1 {
			noBodyStr = defaultNodeStr
		} else {
			nextCaseLine := caseNodes[i+1].Line
			noBodyStr = bodyWrap(
				[]string{indentStmt(depth+1, res)}, depth+1, "", nextCaseLine)
		}

		res = ifWrap(condStr, yesBodyStr, noBodyStr, caseNode.Line)
	}

	ctx.stmts = append(ctx.stmts, res)
	return nil
}

func forStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	if node.Range != nil {
		return forRangeStmt(ctx, node, depth)
	} else if node.Cond != nil {
		return forExprStmt(ctx, node, depth)
	} else {
		return forEverStmt(ctx, node, depth)
	}
}

func forEverStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	labelName := label(node.Position)
	after := []string{gotoWrap(labelName, node.Line)}

	blockStr, err := blockWrap(ctx, node.Body, depth+2, nil, after, labelName, node.Line)
	if err != nil {
		return err
	}

	ctx.stmts = append(ctx.stmts, blockStr)
	return nil
}

func forExprStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	labelName := label(node.Position)

	condNodeStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return err
	}

	if condType != "bool" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on expression does not match expected type bool for conditions",
				condType,
			),
			Node: &node,
		}
	}

	after := []string{gotoWrap(labelName, node.Line)}
	loopBodyStr, err := blockWrap(ctx, node.Body, depth+2, nil, after, "", node.Line)
	if err != nil {
		return err
	}

	ifStmt := ifWrap(condNodeStr, loopBodyStr, emptyBody(node.Line), node.Line)
	before := []string{ifStmt}
	blockStr, err := blockWrap(
		ctx,
		BlockNode{Line: node.Line},
		depth+1,
		before,
		nil,
		labelName,
		node.Line,
	)
	if err != nil {
		return err
	}

	ctx.stmts = append(ctx.stmts, blockStr)
	return nil
}

func forRangeStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	labelName := label(node.Position)

	rangeExprNodeStr, rangeExprType, err := expr(ctx, node.Range.X)
	if err != nil {
		return err
	}

	elemType, err := rangeElemType(node, rangeExprType)
	if err != nil {
		return err
	}

	ctx.varTypes[node.Range.Key] = "int"
	if node.Range.Value != nil {
		ctx.varTypes[*node.Range.Value] = elemType
	}

	before := []string{}
	if node.Range.Value != nil {
		indexExpr := subscript(rangeExprNodeStr, getVar(node.Range.Key, "int"))
		before = append(before, syncWrap(setVar(*node.Range.Value, indexExpr), node.Line))
	}

	after := []string{
		syncWrap(setVar(node.Range.Key, addOp(getVar(node.Range.Key, "int"))), node.Line),
		gotoWrap(labelName, node.Line),
	}

	loopBodyStr, err := blockWrap(ctx, node.Body, depth+3, before, after, "", node.Line)
	if err != nil {
		return err
	}

	condStr := lenCompare(getVar(node.Range.Key, "int"), rangeExprNodeStr)
	ifStmt := ifWrap(condStr, loopBodyStr, emptyBody(node.Line), node.Line)

	labeledBefore := []string{ifStmt}
	labeledBody, err := blockWrap(
		ctx,
		BlockNode{Line: node.Line},
		depth+2,
		labeledBefore,
		nil,
		labelName,
		node.Line,
	)
	if err != nil {
		return err
	}

	outerBefore := []string{
		syncWrap(setVar(node.Range.Key, "0"), node.Line),
		labeledBody,
	}
	blockStr, err := blockWrap(
		ctx,
		BlockNode{Line: node.Line},
		depth+1,
		outerBefore,
		nil,
		"",
		node.Line,
	)
	if err != nil {
		return err
	}

	ctx.stmts = append(ctx.stmts, blockStr)
	return nil
}

func rangeElemType(node ForStmtNode, type_ string) (string, error) {
	if strings.HasPrefix(type_, "[]") {
		return type_[2:], nil
	} else {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf("type %s cannot be used for range", type_),
			Node:    &node,
		}
	}
}

func expr(ctx *transpileContext, node ExprNode) (string, string, error) {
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
		return "", "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *CallExprNode:
		if exprNode.Impure {
			return "", "", &transpilers.TranspileError{
				Message: "impure calls not implemented",
				Node:    node,
			}
		}

		return callExpr(ctx, *exprNode)
	case *ChanExprNode:
		return "", "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *JsonMarshalNode:
		return "", "", &transpilers.TranspileError{
			Message: "JsonMarshal requires tuple assignment",
			Node:    node,
		}
	case *JsonUnmarshalNode:
		return "", "", &transpilers.TranspileError{
			Message: "JsonUnmarshal requires tuple assignment",
			Node:    node,
		}
	case *SliceLiteralNode:
		return sliceLiteral(ctx, *exprNode)
	default:
		return "", "", &transpilers.TranspileError{
			Message: "unexpected ExprNode type",
			Node:    node,
		}
	}
}

func exprTuple(ctx *transpileContext, node ExprNode) ([]string, []string, error) {
	switch n := node.(type) {
	case *CallExprNode:
		return callExprMaybeTuple(ctx, *n)
	case *JsonMarshalNode:
		return jsonMarshal(ctx, *n)
	case *JsonUnmarshalNode:
		return jsonUnmarshal(ctx, *n)
	default:
		return nil, nil, &transpilers.TranspileError{
			Message: "expected function call or json operation with tuple return type",
			Node:    node,
		}
	}
}

func ident(ctx *transpileContext, node IdentNode) (string, string, error) {
	if node.Name == "nil" {
		return "nil", "nil", nil
	}

	varType, exists := ctx.varTypes[node.Name]
	if !exists {
		return "", "", &transpilers.TranspileError{
			Message: "symbol does not exist",
			Node:    &node,
		}
	}

	return getVar(node.Name, varType), varType, nil
}

func basicLiteral(node BasicLitNode) (string, string, error) {
	switch node.Kind {
	case LIT_STRING:
		return stringLit(node.Value), "string", nil
	case LIT_INT:
		return node.Value, "int", nil
	case LIT_FLOAT:
		return node.Value, "float64", nil
	case LIT_BOOL:
		return node.Value, "bool", nil
	case LIT_DURATION:
		value := strings.Replace(node.Value, "time.", "ds.", 1)
		return value, "ds.Duration", nil
	default:
		return "", "", &transpilers.TranspileError{
			Message: "unexpected BasicLitNode type",
			Node:    &node,
		}
	}
}

func binaryExpr(ctx *transpileContext, node BinaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	yStr, yType, err := expr(ctx, node.Y)
	if err != nil {
		return "", "", err
	}

	if node.Op == "*" && ((xType == "int" && yType == "ds.Duration") ||
		(xType == "ds.Duration" && yType == "int")) {
		return binaryOp(xStr, node.Op, yStr), "ds.Duration", nil
	}

	isNilComparison := (xType == "nil" && strings.HasPrefix(yType, "*")) ||
		(yType == "nil" && strings.HasPrefix(xType, "*"))

	if (node.Op == "==" || node.Op == "!=") && isNilComparison {
		if xType == "nil" {
			xStr = fmt.Sprintf("(%s)(%s)", yType, xStr)
		} else {
			yStr = fmt.Sprintf("(%s)(%s)", xType, yStr)
		}

		return binaryOp(xStr, node.Op, yStr), "bool", nil
	}

	if xType != yType {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				xType,
				yType,
			),
			Node: &node,
		}
	}

	var resultType string
	switch node.Op {
	case "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		resultType = "bool"
	default:
		resultType = xType
	}

	return binaryOp(xStr, node.Op, yStr), resultType, nil
}

func unaryExpr(ctx *transpileContext, node UnaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	switch node.Op {
	case "!":
		if xType != "bool" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator !", xType),
				Node:    &node,
			}
		}
	case "-":
		if xType != "int" && xType != "float64" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator -", xType),
				Node:    &node,
			}
		}
	}

	return unaryOp(node.Op, xStr), xType, nil
}

func callExpr(ctx *transpileContext, node CallExprNode) (string, string, error) {
	exprs, types, err := callExprMaybeTuple(ctx, node)
	if err != nil {
		return "", "", err
	}

	if len(exprs) == 0 {
		return "", "", nil
	}

	if len(exprs) != 1 {
		return "", "", &transpilers.TranspileError{
			Message: "expected non tuple value",
			Node:    &node,
		}
	}

	return exprs[0], types[0], nil
}

func callExprMaybeTuple(
	ctx *transpileContext,
	node CallExprNode,
) ([]string, []string, error) {
	funcArgTypes := map[string][]string{
		"HttpListen":  {"string", "string"},
		"HttpRequest": {"string", "string", "map[string]string", "[]byte"},
		"Sleep":       {"ds.Duration"},
	}

	funcRetTypes := map[string][]string{
		"HttpListen":  {"[]byte", "*string"},
		"HttpRequest": {"[]byte", "*string"},
	}

	argTypes, ok := funcArgTypes[node.Fun]
	if !ok {
		return nil, nil, &transpilers.TranspileError{
			Message: "function calls not implemented",
			Node:    &node,
		}
	}

	retTypes := funcRetTypes[node.Fun]
	args, retVarNames, err := argsList(ctx, node.Args, argTypes, node.Fun, node, retTypes)
	if err != nil {
		return nil, nil, err
	}

	allArgs := append([]string{fmt.Sprintf("%d", node.Line)}, args...)
	ctx.stmts = append(ctx.stmts, funcCall(node.Fun, allArgs))

	if len(retVarNames) == 0 {
		return []string{}, []string{}, nil
	}

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func jsonMarshal(
	ctx *transpileContext,
	node JsonMarshalNode,
) ([]string, []string, error) {
	valueExpr, _, err := expr(ctx, node.Value)
	if err != nil {
		return nil, nil, err
	}

	valueArg := funcLit("any", valueExpr)

	retTypes := []string{"[]byte", "*string"}
	retVarNames := []string{retVar(node.Position, 0), retVar(node.Position, 1)}

	args := []string{
		fmt.Sprintf("%d", node.Line),
		valueArg,
		retFunc(retVarNames, retTypes),
	}

	ctx.stmts = append(ctx.stmts, funcCall("JsonMarshal", args))

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func jsonUnmarshal(
	ctx *transpileContext,
	node JsonUnmarshalNode,
) ([]string, []string, error) {
	dataExpr, dataType, err := expr(ctx, node.Data)
	if err != nil {
		return nil, nil, err
	}

	if dataType != "[]byte" {
		return nil, nil, &transpilers.TranspileError{
			Message: fmt.Sprintf("JsonUnmarshal expects []byte but got %s", dataType),
			Node:    &node,
		}
	}

	targetType, err := type_(node.TargetType)
	if err != nil {
		return nil, nil, err
	}

	dataArg := funcLit("[]byte", dataExpr)

	retTypes := []string{targetType, "*string"}
	retVarNames := []string{retVar(node.Position, 0), retVar(node.Position, 1)}

	args := []string{
		fmt.Sprintf("%d", node.Line),
		dataArg,
		retFunc(retVarNames, retTypes),
	}

	funcName := fmt.Sprintf("JsonUnmarshal[%s]", targetType)
	ctx.stmts = append(ctx.stmts, funcCall(funcName, args))

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func sliceLiteral(ctx *transpileContext, node SliceLiteralNode) (string, string, error) {
	elemType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	sliceType := sliceType(elemType)

	res := sliceLitPrefix(elemType)

	for idx, elemNode := range node.Elems {
		elemNodeStr, elemExprType, err := expr(ctx, elemNode)
		if err != nil {
			return "", "", err
		}

		if !typesMatch(elemType, elemExprType) {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on element does not match slice type %s",
					elemExprType,
					elemType,
				),
				Node: &node,
			}
		}

		if idx < len(node.Elems)-1 {
			res += elemWithComma(elemNodeStr)
		} else {
			res += elemNodeStr
		}
	}

	res += "}"

	return res, sliceType, nil
}
