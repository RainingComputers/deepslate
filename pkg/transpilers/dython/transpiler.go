package dython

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

func Transpile(node ProgramNode) (string, error) {
	if len(node.Decls) == 0 {
		return "", nil
	}

	program := dupherImport()

	for _, declNode := range node.Decls {
		declNodeStr, err := decl(declNode)
		if err != nil {
			return "", err
		}

		program += declNodeStr
	}

	return program, nil
}

func decl(node DeclNode) (string, error) {
	switch declNode := node.(type) {
	case *FuncDeclNode:
		return funcDecl(*declNode)
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected DeclNode type",
			Node:    node,
		}
	}
}

func funcDecl(node FuncDeclNode) (string, error) {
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

	return flowFunc(node.Name, paramsNodeStr, bodyNodeStr), nil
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
		return typeNode.Name, nil
	case *QueueTypeNode:
		return "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *ListTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return listType(elemType), nil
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
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected TypeNode type",
			Node:    node,
		}
	}
}

func block(ctx *transpileContext, node BlockNode, depth int) (string, error) {
	return blockWrap(ctx, node, depth, nil, nil, "")
}

func blockWrap(
	ctx *transpileContext,
	node BlockNode,
	depth int,
	before []string,
	after []string,
	label string,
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
		return emptyBody(), nil
	}

	return bodyWrap(allStmts, depth, label), nil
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
	switch n := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *n)
	case *ExprStmtNode:
		exprStr, _, err := expr(ctx, n.X)
		if err != nil {
			return err
		}

		if exprStr != "" {
			ctx.stmts = append(ctx.stmts, syncWrap(exprStr))
		}
		return nil
	case *CreateTaskStmtNode:
		return &transpilers.TranspileError{
			Message: "spawning tasks not implemented",
			Node:    node,
		}
	case *QueuePutStmtNode:
		return &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *AssignStmtNode:
		return assign(ctx, *n)
	case *AssignTupleStmtNode:
		return assignTuple(ctx, *n)
	case *IfStmtNode:
		return ifStmt(ctx, *n, depth)
	case *ForStmtNode:
		return forStmt(ctx, *n, depth)
	case *WhileStmtNode:
		return whileStmt(ctx, *n, depth)
	case *MatchStmtNode:
		return matchStmt(ctx, *n, depth)
	case *ReturnStmtNode:
		return return_(ctx, *n)
	case *ReturnTupleStmtNode:
		return returnTuple(ctx, *n)
	default:
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("unexpected statement type: %T", node),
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
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Name, zeroVal(varType))))
		return nil
	}

	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return err
	}

	if varType != initType {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				varType,
				initType,
			),
			Node: &node,
		}
	}

	ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Name, initNodeStr)))
	return nil
}

func zeroVal(typ string) string {
	switch typ {
	case "bool":
		return "False"
	case "int":
		return "0"
	case "float":
		return "0.0"
	case "str":
		return "\"\""
	case "bytes":
		return "b\"\""
	default:
		return "None"
	}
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

	ctx.stmts = append(ctx.stmts, syncWrap(setVar(node.Lhs, rhsNodeStr)))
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
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(name, rhsNodeStr[i])))
	}

	return nil
}

func return_(ctx *transpileContext, node ReturnStmtNode) error {
	retNodeStr, retType, err := expr(ctx, node.Result)
	if err != nil {
		return err
	}

	if ctx.retType != "" && retType != ctx.retType {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on return expression does not match type %s for return",
				retType,
				ctx.retType,
			),
			Node: node.Result,
		}
	}

	ctx.stmts = append(ctx.stmts, retWrap(setVar("__return__", retNodeStr)))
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
	if ctx.retType != "" && retType != ctx.retType {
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
		ctx.stmts = append(ctx.stmts, syncWrap(setVar(varName, retExpr)))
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
		noBodyStr = emptyBody()
	} else {
		noBodyStr, err = block(ctx, *node.Else, depth+1)
		if err != nil {
			return err
		}
	}

	ctx.stmts = append(ctx.stmts, ifWrap(condNodeStr, yesBodyStr, noBodyStr))
	return nil
}

func matchStmt(ctx *transpileContext, node MatchStmtNode, depth int) error {
	tagNodeStr, tagType, err := expr(ctx, node.Expr)
	if err != nil {
		return err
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
			return err
		}
	} else {
		defaultNodeStr = emptyBody()
	}

	res := ""

	for i := len(caseNodes) - 1; i >= 0; i-- {
		caseNode := caseNodes[i]

		caseExprNodeStr, caseExprType, err := expr(ctx, caseNode.Pattern)
		if err != nil {
			return err
		}

		if caseExprType != tagType {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s for case does not match type %s on match expression",
					caseExprType,
					tagType,
				),
				Node: caseNode,
			}
		}

		condStr := binaryOp(tagNodeStr, "==", caseExprNodeStr)

		yesBodyStr, err := block(
			ctx,
			BlockNode{Stmts: caseNode.Body, Position: caseNode.Position},
			depth+i+1,
		)
		if err != nil {
			return err
		}

		var noBodyStr string
		if i == len(caseNodes)-1 {
			noBodyStr = defaultNodeStr
		} else {
			noBodyStr = bodyWrap([]string{indentStmt(depth+1, res)}, depth+1, "")
		}

		res = ifWrap(condStr, yesBodyStr, noBodyStr)
	}

	ctx.stmts = append(ctx.stmts, res)
	return nil
}

func forStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	labelName := label(node.Position)

	rangeExprNodeStr, rangeExprType, err := expr(ctx, node.Iter)
	if err != nil {
		return err
	}

	if !strings.HasPrefix(rangeExprType, "list[") {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("for loop requires list type, got %s", rangeExprType),
			Node:    &node,
		}
	}

	elemType := rangeExprType[5 : len(rangeExprType)-1]

	ctx.varTypes[node.Key] = "int"
	if node.Value != nil {
		ctx.varTypes[*node.Value] = elemType
	}

	before := []string{}
	if node.Value != nil {
		indexExpr := subscript(rangeExprNodeStr, getVar(node.Key, "int"))
		before = append(before, syncWrap(setVar(*node.Value, indexExpr)))
	}

	after := []string{
		syncWrap(setVar(node.Key, addOp(getVar(node.Key, "int")))),
		gotoWrap(labelName),
	}

	loopBodyStr, err := blockWrap(ctx, node.Body, depth+3, before, after, "")
	if err != nil {
		return err
	}

	condStr := lenCompare(getVar(node.Key, "int"), rangeExprNodeStr)
	ifStmt := ifWrap(condStr, loopBodyStr, emptyBody())

	labeledBefore := []string{ifStmt}
	labeledBody, err := blockWrap(
		ctx,
		BlockNode{},
		depth+2,
		labeledBefore,
		nil,
		labelName,
	)
	if err != nil {
		return err
	}

	outerBefore := []string{
		syncWrap(setVar(node.Key, "0")),
		labeledBody,
	}
	blockStr, err := blockWrap(ctx, BlockNode{}, depth+1, outerBefore, nil, "")
	if err != nil {
		return err
	}

	ctx.stmts = append(ctx.stmts, blockStr)
	return nil
}

func whileStmt(ctx *transpileContext, node WhileStmtNode, depth int) error {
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

	after := []string{gotoWrap(labelName)}
	loopBodyStr, err := blockWrap(ctx, node.Body, depth+2, nil, after, "")
	if err != nil {
		return err
	}

	ifStmt := ifWrap(condNodeStr, loopBodyStr, emptyBody())
	before := []string{ifStmt}
	blockStr, err := blockWrap(ctx, BlockNode{}, depth+1, before, nil, labelName)
	if err != nil {
		return err
	}

	ctx.stmts = append(ctx.stmts, blockStr)
	return nil
}

func expr(ctx *transpileContext, node ExprNode) (string, string, error) {
	switch n := node.(type) {
	case *IdentNode:
		return ident(ctx, *n)
	case *BasicLitNode:
		return basicLiteral(*n)
	case *BinaryExprNode:
		return binaryExpr(ctx, *n)
	case *UnaryExprNode:
		return unaryExpr(ctx, *n)
	case *CallExprNode:
		return callExpr(ctx, *n)
	case *AwaitExprNode:
		return "", "", &transpilers.TranspileError{
			Message: "await expressions not yet implemented",
			Node:    node,
		}
	case *QueueExprNode:
		return "", "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *QueueGetNode:
		return "", "", &transpilers.TranspileError{
			Message: "channels not implemented",
			Node:    node,
		}
	case *JsonMarshalNode:
		return "", "", &transpilers.TranspileError{
			Message: "json_marshal requires tuple assignment",
			Node:    node,
		}
	case *JsonUnmarshalNode:
		return "", "", &transpilers.TranspileError{
			Message: "json_unmarshal requires tuple assignment",
			Node:    node,
		}
	case *ListLiteralNode:
		return listLiteral(ctx, *n)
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
	if node.Name == "None" {
		return "None", "None", nil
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
		return stringLit(node.Value), "str", nil
	case LIT_INT:
		return node.Value, "int", nil
	case LIT_FLOAT:
		return node.Value, "float", nil
	case LIT_BOOL:
		if node.Value == "True" {
			return "True", "bool", nil
		}
		return "False", "bool", nil
	default:
		return "", "", &transpilers.TranspileError{
			Message: "unexpected literal type",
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

	switch node.Op {
	case "==", "!=", "<", ">", "<=", ">=":
		return binaryOp(xStr, node.Op, yStr), "bool", nil
	case "and", "or":
		if xType != "bool" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("operator %s requires bool operands", node.Op),
				Node:    &node,
			}
		}
		return binaryOp(xStr, node.Op, yStr), "bool", nil
	case "+", "-", "*", "/", "%":
		if xType != "int" && xType != "float" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("operator %s requires numeric operands", node.Op),
				Node:    &node,
			}
		}
		return binaryOp(xStr, node.Op, yStr), xType, nil
	default:
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("unexpected operator: %s", node.Op),
			Node:    &node,
		}
	}
}

func unaryExpr(ctx *transpileContext, node UnaryExprNode) (string, string, error) {
	xStr, xType, err := expr(ctx, node.X)
	if err != nil {
		return "", "", err
	}

	switch node.Op {
	case "not":
		if xType != "bool" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator not", xType),
				Node:    &node,
			}
		}
		return unaryOp("not ", xStr), "bool", nil
	case "-":
		if xType != "int" && xType != "float" {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator -", xType),
				Node:    &node,
			}
		}
		return unaryOp("-", xStr), xType, nil
	default:
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("unexpected unary operator: %s", node.Op),
			Node:    &node,
		}
	}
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
		"http_listen":    {"str", "str"},
		"http_request":   {"str", "str", "dict[str,str]", "bytes"},
		"sleep":          {"float"},
		"json_unmarshal": {"bytes"},
	}

	funcRetTypes := map[string][]string{
		"http_listen":    {"bytes", "error"},
		"http_request":   {"bytes", "error"},
		"json_unmarshal": {"list[int]", "error"},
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

	ctx.stmts = append(ctx.stmts, funcCall(node.Fun, args))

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

	valueArg := funcLit("", valueExpr)
	retTypes := []string{"bytes", "error"}
	retVarNames := []string{retVar(node.Position, 0), retVar(node.Position, 1)}

	args := []string{valueArg, retFunc(retVarNames, retTypes)}

	ctx.stmts = append(ctx.stmts, funcCall("json_marshal", args))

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

	if dataType != "bytes" {
		return nil, nil, &transpilers.TranspileError{
			Message: fmt.Sprintf("json_unmarshal expects bytes but got %s", dataType),
			Node:    &node,
		}
	}

	targetType, err := type_(node.TargetType)
	if err != nil {
		return nil, nil, err
	}

	dataArg := funcLit("", dataExpr)
	retTypes := []string{targetType, "error"}
	retVarNames := []string{retVar(node.Position, 0), retVar(node.Position, 1)}

	args := []string{dataArg, retFunc(retVarNames, retTypes)}

	ctx.stmts = append(ctx.stmts, funcCall("json_unmarshal", args))

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func listLiteral(ctx *transpileContext, node ListLiteralNode) (string, string, error) {
	if len(node.Elems) == 0 {
		// TODO: fix type issue with empty lists
		return "[]", "list[None]", nil
	}

	var elemStrs []string
	var elemType string

	for i, elem := range node.Elems {
		elemStr, eType, err := expr(ctx, elem)
		if err != nil {
			return "", "", err
		}

		if i == 0 {
			elemType = eType
		} else if eType != elemType {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on element does not match list type %s",
					eType,
					elemType,
				),
				Node: &node,
			}
		}

		elemStrs = append(elemStrs, elemStr)
	}

	return list(elemStrs), listType(elemType), nil
}
