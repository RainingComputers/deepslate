package dython

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

func Transpile(
	node ProgramNode, source string,
	importMetadata func(string) (transpilers.FuncMetadataOptional, error),
) (string, error) {
	if len(node.Decls) == 0 {
		return "", nil
	}

	program := dupherImport()

	for _, declNode := range node.Decls {
		funcDeclNode, ok := declNode.(*FuncDeclNode)
		if !ok {
			return "", &transpilers.TranspileError{
				Message: "unexpected DeclNode type",
				Node:    declNode,
			}
		}

		declNodeStr, err := funcDecl(*funcDeclNode, source, importMetadata)
		if err != nil {
			return "", err
		}

		program += declNodeStr
	}

	return program, nil
}

func funcDecl(
	node FuncDeclNode, source string,
	importMetadata func(string) (transpilers.FuncMetadataOptional, error),
) (string, error) {
	ctx := newTranspileContext(importMetadata)

	readParamsStmts, err := params(ctx, node.Params)
	if err != nil {
		return "", err
	}

	if node.Result != nil {
		retType, err := type_(node.Result)
		if err != nil {
			return "", err
		}

		ctx.SetRetType(retType)
	}

	bodyNodeStr, err := blockWrap(
		ctx, node.Body, 2, readParamsStmts, nil, "", node.Body.Position,
	)
	if err != nil {
		return "", err
	}

	return flowFunc(node.Name, bodyNodeStr, source), nil
}

func params(ctx *transpileContext, node []ParamNode) ([]string, error) {
	var readParamsStmts []string

	for _, paramNode := range node {
		paramType, err := type_(paramNode.Type)
		if err != nil {
			return nil, err
		}

		ctx.DefineVar(paramNode.Name, paramType)

		readParamsStmts = append(
			readParamsStmts,
			syncWrap(setVar(paramNode.Name, getVar(paramNode.Name, paramType)), 1),
		)
	}

	return readParamsStmts, nil
}

func type_(node TypeNode) (string, error) {
	switch typeNode := node.(type) {
	case *BasicTypeNode:
		return typeNode.Name, nil
	case *QueueTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("ds.ChanRef[%s]", elemType), nil
	case *LockTypeNode:
		return "ds.MutexRef", nil
	case *WaitGroupTypeNode:
		return "ds.WgRef", nil
	case *ListTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return listType(elemType), nil
	case *DictTypeNode:
		keyType, err := type_(typeNode.Key)
		if err != nil {
			return "", err
		}

		valType, err := type_(typeNode.Value)
		if err != nil {
			return "", err
		}

		return dictType(keyType, valType), nil
	case *UserTypeNode:
		if typeNode.Name == "None" {
			return "", nil
		}

		return typeNode.Name, nil
	case *ResultTypeNode:
		return type_(typeNode.BaseType)
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected TypeNode type",
			Node:    node,
		}
	}
}

func block(ctx *transpileContext, node BlockNode, depth int) (string, error) {
	return blockWrap(ctx, node, depth, nil, nil, "", node.Position)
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

		for _, emitted := range ctx.DrainStmts() {
			result = append(result, indentStmt(depth, emitted))
		}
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
			ctx.Emit(syncWrap(exprStr, n.Line))
		}
		return nil
	case *CreateTaskStmtNode:
		return createTaskStmt(ctx, *n)
	case *QueuePutStmtNode:
		return queuePutStmt(ctx, *n)
	case *AssignStmtNode:
		return assign(ctx, *n)
	case *IfStmtNode:
		return ifStmt(ctx, *n, depth)
	case *ForStmtNode:
		return forStmt(ctx, *n, depth)
	case *WhileStmtNode:
		return whileStmt(ctx, *n, depth)
	case *MatchStmtNode:
		return matchStmt(ctx, *n, depth)
	case *SelectStmtNode:
		return selectStmt(ctx, *n, depth)
	case *ReturnStmtNode:
		return return_(ctx, *n)
	case *AddTaskGroupStmtNode:
		return addTaskGroupStmt(ctx, *n)
	case *WaitTaskGroupStmtNode:
		return waitTaskGroupStmt(ctx, *n)
	case *DoneTaskGroupStmtNode:
		return doneTaskGroupStmt(ctx, *n)
	case *LockStmtNode:
		return lockStmtDython(ctx, *n)
	case *UnlockStmtNode:
		return unlockStmtDython(ctx, *n)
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

	ctx.DefineVar(node.Name, varType)

	if node.Init == nil {
		if _, ok := node.Type.(*LockTypeNode); ok {
			ctx.EmitSuspend(mutexCreateWrap(node.Name, node.Line))
			return nil
		}

		if _, ok := node.Type.(*QueueTypeNode); ok {
			ctx.EmitSuspend(chanCreateWrap(node.Name, node.Line))
			return nil
		}

		ctx.Emit(syncWrap(setVar(node.Name, zeroVal(varType)), node.Line))
		return nil
	}

	if _, ok := node.Init.(*QueueExprNode); ok {
		ctx.EmitSuspend(chanCreateWrap(node.Name, node.Line))
		return nil
	}

	if _, ok := node.Init.(*LockExprNode); ok {
		ctx.EmitSuspend(mutexCreateWrap(node.Name, node.Line))
		return nil
	}

	if _, ok := node.Init.(*WaitGroupExprNode); ok {
		ctx.EmitSuspend(waitGroupCreateWrap(node.Name, "0", node.Line))
		return nil
	}

	initNodeStr, initType, err := expr(ctx, node.Init)
	if err != nil {
		return err
	}

	if notSameType(initType, varType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				varType,
				initType,
			),
			Node: &node,
		}
	}

	ctx.Emit(syncWrap(setVar(node.Name, initNodeStr), node.Line))
	return nil
}

func zeroVal(typ string) string {
	switch {
	case typ == "bool":
		return "False"
	case typ == "int":
		return "0"
	case typ == "float":
		return "0.0"
	case typ == "str":
		return "\"\""
	case typ == "bytes":
		return "b\"\""
	case isList(typ):
		return "[]"
	case isDict(typ):
		return "{}"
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

	ctx.DefineVar(node.Lhs, rhsType)

	ctx.Emit(syncWrap(
		setVarMaybeVolatile(node.Lhs, rhsNodeStr, rhsType), node.Line,
	))
	return nil
}

func return_(ctx *transpileContext, node ReturnStmtNode) error {
	if node.Result == nil {
		if ctx.ReturnType() != "" {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"return without value in function with return type %s",
					ctx.ReturnType(),
				),
				Node: &node,
			}
		}

		ctx.Emit(retWrap("None", node.Line))
		return nil
	}

	retNodeStr, retType, err := expr(ctx, node.Result)
	if err != nil {
		return err
	}

	if ctx.ReturnType() != "" && notSameType(retType, ctx.ReturnType()) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on return expression does not match type %s for return",
				retType,
				ctx.ReturnType(),
			),
			Node: node.Result,
		}
	}

	ctx.Emit(retWrap(setVar("__return_0__", retNodeStr), node.Line))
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

	branch := ctx.BeginBranchVolatiles()

	yesBodyStr, err := block(ctx, node.Then, depth+1)
	if err != nil {
		return err
	}

	ctx.NextBranchVolatiles(branch)

	var noBodyStr string
	if node.Else == nil {
		noBodyStr = emptyBody(node.Line)
	} else {
		noBodyStr, err = block(ctx, *node.Else, depth+1)
		if err != nil {
			return err
		}
	}

	ctx.NextBranchVolatiles(branch)
	ctx.EndBranchVolatiles(branch)

	ctx.Emit(ifWrap(condNodeStr, yesBodyStr, noBodyStr, node.Line))
	return nil
}

func matchStmt(ctx *transpileContext, node MatchStmtNode, depth int) error {
	tagNodeStr, tagType, err := expr(ctx, node.Expr)
	if err != nil {
		return err
	}

	var defaultNode *BlockNode
	var caseNodes []CaseClauseNode
	for _, caseNode := range node.Cases {
		if caseNode.Default {
			defaultNode = &BlockNode{
				Stmts:    caseNode.Body,
				Position: caseNode.Position,
				Line:     caseNode.Line,
			}
		} else {
			caseNodes = append(caseNodes, caseNode)
		}
	}

	branch := ctx.BeginBranchVolatiles()

	var defaultNodeStr string
	if defaultNode != nil {
		defaultNodeStr, err = block(ctx, *defaultNode, depth+len(caseNodes))
		if err != nil {
			return err
		}
	} else {
		defaultNodeStr = emptyBody(node.Line)
	}

	ctx.NextBranchVolatiles(branch)

	result := ""

	for i := len(caseNodes) - 1; i >= 0; i-- {
		caseNode := caseNodes[i]

		caseExprNodeStr, caseExprType, err := expr(ctx, caseNode.Pattern)
		if err != nil {
			return err
		}

		if notSameType(caseExprType, tagType) {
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

		ctx.NextBranchVolatiles(branch)

		var noBodyStr string
		if i == len(caseNodes)-1 {
			noBodyStr = defaultNodeStr
		} else {
			nextCaseLine := caseNodes[i+1].Line
			noBodyStr = bodyWrap(
				[]string{indentStmt(depth+1, result)}, depth+1, "", nextCaseLine)
		}

		result = ifWrap(condStr, yesBodyStr, noBodyStr, caseNode.Line)
	}

	ctx.EndBranchVolatiles(branch)

	ctx.Emit(result)
	return nil
}

func selectStmt(ctx *transpileContext, node SelectStmtNode, depth int) error {
	var defaultNode *BlockNode
	var caseNodes []SelectCaseNode
	for _, caseNode := range node.Cases {
		if caseNode.Default {
			defaultNode = &BlockNode{
				Stmts:    caseNode.Body,
				Position: caseNode.Position,
				Line:     caseNode.Line,
			}
		} else {
			caseNodes = append(caseNodes, caseNode)
		}
	}

	chanVars, chanTypes, elemTypes, assignVars, err :=
		selectCaseChannelTypes(ctx, caseNodes)
	if err != nil {
		return err
	}

	dataVar := fmt.Sprintf("__select_%d_data__", node.Position)
	idxVar := fmt.Sprintf("__select_%d_idx__", node.Position)
	recvAnyStr := recvAnyWrap(
		chanVars, chanTypes, dataVar, idxVar, defaultNode != nil, node.Line,
	)

	ctx.MarkSuspend()

	branch := ctx.BeginBranchVolatiles()

	var defaultNodeStr string
	if defaultNode != nil {
		defaultNodeStr, err = block(ctx, *defaultNode, depth+len(caseNodes))
		if err != nil {
			return err
		}
	} else {
		defaultNodeStr = emptyBody(node.Line)
	}

	ctx.NextBranchVolatiles(branch)

	result, err := selectIfChain(
		ctx, caseNodes, elemTypes, assignVars,
		dataVar, idxVar, defaultNodeStr, depth, branch,
	)
	if err != nil {
		return err
	}

	ctx.EndBranchVolatiles(branch)

	ctx.Emit(recvAnyStr)
	ctx.Emit(result)
	return nil
}

func selectCaseChannelTypes(
	ctx *transpileContext,
	caseNodes []SelectCaseNode,
) ([]string, []string, []string, []string, error) {
	var chanVars []string
	var chanTypes []string
	var elemTypes []string
	var assignVars []string

	for _, caseNode := range caseNodes {
		var queueName, assignName string
		switch op := caseNode.Op.(type) {
		case *QueueGetOpNode:
			queueName = op.Queue
		case *QueueGetAssignOpNode:
			queueName = op.Queue
			assignName = op.Name
		default:
			return nil, nil, nil, nil, &transpilers.TranspileError{
				Message: "unexpected channel operation in select case",
				Node:    caseNode.Op,
			}
		}

		chanType, exists := ctx.VarType(queueName)
		if !exists {
			return nil, nil, nil, nil, &transpilers.TranspileError{
				Message: fmt.Sprintf("symbol %s does not exist", queueName),
				Node:    caseNode.Op,
			}
		}

		if !isChanRef(chanType) {
			return nil, nil, nil, nil, &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"expected ds.ChanRef type for select case but got %s", chanType,
				),
				Node: caseNode.Op,
			}
		}

		elemType, err := chanElemType(chanType)
		if err != nil {
			return nil, nil, nil, nil, err
		}

		if assignName != "" {
			ctx.DefineVar(assignName, elemType)
		}

		chanVars = append(chanVars, queueName)
		chanTypes = append(chanTypes, chanType)
		elemTypes = append(elemTypes, elemType)
		assignVars = append(assignVars, assignName)
	}

	return chanVars, chanTypes, elemTypes, assignVars, nil
}

func selectIfChain(
	ctx *transpileContext,
	caseNodes []SelectCaseNode,
	elemTypes []string,
	assignVars []string,
	dataVar string,
	idxVar string,
	defaultNodeStr string,
	depth int,
	branch transpilers.BranchVolatiles,
) (string, error) {
	result := ""

	for i := len(caseNodes) - 1; i >= 0; i-- {
		caseNode := caseNodes[i]
		condStr := selectIdxCheck(idxVar, i)

		var beforeStmts []string
		if assignVars[i] != "" {
			beforeStmts = append(
				beforeStmts,
				deserWrap(dataVar, elemTypes[i], assignVars[i], caseNode.Line),
			)
		}

		yesBodyStr, err := blockWrap(
			ctx,
			BlockNode{
				Stmts:    caseNode.Body,
				Position: caseNode.Position,
				Line:     caseNode.Line,
			},
			depth+i+1,
			beforeStmts,
			nil,
			"",
			caseNode.Line,
		)
		if err != nil {
			return "", err
		}

		ctx.NextBranchVolatiles(branch)

		var noBodyStr string
		if i == len(caseNodes)-1 {
			noBodyStr = defaultNodeStr
		} else {
			nextCaseLine := caseNodes[i+1].Line
			noBodyStr = bodyWrap(
				[]string{indentStmt(depth+1, result)}, depth+1, "", nextCaseLine,
			)
		}

		result = ifWrap(condStr, yesBodyStr, noBodyStr, caseNode.Line)
	}

	return result, nil
}

func forStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
	labelName := label(node.Position)

	rangeExprNodeStr, rangeExprType, err := expr(ctx, node.Iter)
	if err != nil {
		return err
	}

	elemType, err2 := rangeElemType(node, rangeExprType)
	if err2 != nil {
		return err2
	}

	ctx.DefineVar(node.Key, "int")
	if node.Value != nil {
		ctx.DefineVar(*node.Value, elemType)
	}

	before := []string{}
	if node.Value != nil {
		indexExpr := subscript(rangeExprNodeStr, getVar(node.Key, "int"))
		before = append(before, syncWrap(setVar(*node.Value, indexExpr), node.Line))
	}

	after := []string{
		syncWrap(setVar(node.Key, inc(getVar(node.Key, "int"))), node.Line),
		gotoWrap(labelName, node.Line),
	}

	watch := ctx.BeginVolatileReadsWatch()

	loopBodyStr, err := blockWrap(ctx, node.Body, depth+3, before, after, "", node.Line)
	if err != nil {
		return err
	}

	err = ctx.EndVolatileReadsWatch(watch)
	if err != nil {
		return err
	}

	condStr := lenCompare(getVar(node.Key, "int"), rangeExprNodeStr)
	ifStmt := ifWrap(condStr, loopBodyStr, emptyBody(node.Line), node.Line)

	labeledBefore := []string{ifStmt}
	labeledBody, err := blockWrap(
		ctx,
		BlockNode{},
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
		syncWrap(setVar(node.Key, "0"), node.Line),
		labeledBody,
	}
	blockStr, err := blockWrap(ctx, BlockNode{}, depth+1, outerBefore, nil, "", node.Line)
	if err != nil {
		return err
	}

	ctx.Emit(blockStr)
	return nil
}

func whileStmt(ctx *transpileContext, node WhileStmtNode, depth int) error {
	labelName := label(node.Position)

	watch := ctx.BeginVolatileReadsWatch()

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

	err = ctx.EndVolatileReadsWatch(watch)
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

	ctx.Emit(blockStr)
	return nil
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
		return callExpr(ctx, *n, false)
	case *AwaitCallExprNode:
		return callExpr(ctx, n.X, true)
	case *QueueExprNode:
		return queueExpr(ctx, *n)
	case *QueueGetNode:
		return queueGetExpr(ctx, *n)
	case *LockExprNode:
		return lockExpr(ctx, *n)
	case *WaitGroupExprNode:
		return waitGroupExpr(ctx, *n)
	case *IsInstanceNode:
		return isinstance(ctx, *n)
	case *ListLiteralNode:
		return listLiteral(ctx, *n)
	case *DictLiteralNode:
		return dictLiteral(ctx, *n)
	default:
		return "", "", &transpilers.TranspileError{
			Message: "unexpected ExprNode type",
			Node:    node,
		}
	}
}

func ident(ctx *transpileContext, node IdentNode) (string, string, error) {
	varType, exists := ctx.VarType(node.Name)
	if !exists {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Name),
			Node:    &node,
		}
	}

	if ctx.IsInvalidatedVolatile(node.Name) {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("cannot hold %s across await point", node.Name),
			Node:    &node,
		}
	}

	ctx.RecordVolatileRead(node.Name, &node)

	return getVar(node.Name, varType), varType, nil
}

func basicLiteral(node BasicLitNode) (string, string, error) {
	switch node.Kind {
	case LIT_STRING:
		return stringLit(node.Value), "str", nil
	case LIT_BYTES:
		return bytesLit(node.Value), "bytes", nil
	case LIT_INT:
		return node.Value, "int", nil
	case LIT_FLOAT:
		return node.Value, "float", nil
	case LIT_BOOL:
		return node.Value, "bool", nil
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

	if notSameType(yType, xType) && notSameType(xType, yType) {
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

func callExpr(
	ctx *transpileContext, node CallExprNode, isAwait bool,
) (string, string, error) {
	calleeType, _ := ctx.VarType(node.Fun)
	if calleeType == "ds.WriteRespFuncRef" {
		return callExprWriteResp(ctx, node, isAwait)
	}

	metaOptional, err := ctx.funcMeta(node.Fun)
	if err != nil {
		return "", "", &transpilers.TranspileError{
			Message: err.Error(),
			Node:    &node,
		}
	}

	if !metaOptional.Ok {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"%s is not defined", node.Fun,
			),
			Node: &node,
		}
	}

	funcMeta := metaOptional.Metadata

	if funcMeta.Err != "" {
		return "", "", &transpilers.TranspileError{
			Message: funcMeta.Err,
			Node:    &node,
		}
	}

	retType, err := callExprRetType(node, funcMeta.Ret, funcMeta.TypeArg)
	if err != nil {
		return "", "", err
	}

	requiresAwait := funcMeta.FuncType == transpilers.FuncTypeProgram ||
		funcMeta.FuncType == transpilers.FuncTypeBlock ||
		funcMeta.FuncType == transpilers.FuncTypeImpure

	if requiresAwait && !isAwait {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("%s requires await", node.Fun),
			Node:    &node,
		}
	}

	if funcMeta.FuncType == transpilers.FuncTypePure && isAwait {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("await not supported for %s", node.Fun),
			Node:    &node,
		}
	}

	switch funcMeta.FuncType {
	case transpilers.FuncTypeProgram:
		return callExprProgram(ctx, node, retType, funcMeta)

	case transpilers.FuncTypeBlock:
		return callExprBlock(ctx, node, retType, funcMeta)

	case transpilers.FuncTypeImpure:
		return callExprImpure(ctx, node, retType, funcMeta)

	case transpilers.FuncTypePure:
		return callExprPure(ctx, node, retType, funcMeta)

	default:
		return "", "", &transpilers.TranspileError{
			Message: "unknown function type",
			Node:    &node,
		}
	}
}

func callExprRetType(
	node CallExprNode,
	funcMetaRetTypes []string,
	funcMetaTypeArg string,
) (string, error) {
	if len(funcMetaRetTypes) > 1 {
		return "", &transpilers.TranspileError{
			Message: "multiple return values not supported",
			Node:    &node,
		}
	}

	if node.TypeParam != nil {
		if funcMetaTypeArg == "" {
			return "", &transpilers.TranspileError{
				Message: fmt.Sprintf("type parameter not supported for %s", node.Fun),
				Node:    &node,
			}
		}

		typeParamStr, err := type_(node.TypeParam)
		if err != nil {
			return "", err
		}

		return typeParamStr, nil
	}

	if funcMetaTypeArg != "" {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf("%s requires a type parameter", node.Fun),
			Node:    &node,
		}
	}

	if len(funcMetaRetTypes) == 0 {
		return "", nil
	}

	return funcMetaRetTypes[0], nil

}

func callExprProgram(
	ctx *transpileContext,
	node CallExprNode,
	retType string,
	funcMeta transpilers.FuncMetadata,
) (string, string, error) {
	funcName := funcMeta.ImplName

	entries, err := argsListProgram(
		ctx, node.Args, funcMeta.Args, funcMeta.ArgNames, funcName, node,
	)
	if err != nil {
		return "", "", err
	}

	spawnIdVar := retVar(node.Position, 0)
	ctx.EmitSuspend(funcCallProgram(funcName, entries, spawnIdVar, node.Line))

	retVarName := retVar(node.Position, 1)

	var retEntries []string
	if retType != "" {
		retEntries = append(
			retEntries, joinRetEntry(retVarName, retType, 0),
		)
	}

	ctx.Emit(joinWrap(spawnIdVar, retEntries, node.Line))

	if retType == "" {
		return "", "", nil
	}

	return getVar(retVarName, retType), retType, nil
}

func callExprWriteResp(
	ctx *transpileContext, node CallExprNode, isAwait bool,
) (string, string, error) {
	if isAwait {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("await not supported for %s", node.Fun),
			Node:    &node,
		}
	}

	if ctx.IsInvalidatedVolatile(node.Fun) {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("cannot hold %s across await point", node.Fun),
			Node:    &node,
		}
	}

	ctx.RecordVolatileRead(node.Fun, &node)

	args, err := argsListPure(
		ctx, node.Args, []string{"int", "bytes"}, node.Fun, node,
	)
	if err != nil {
		return "", "", err
	}

	call := fmt.Sprintf(
		"%s(%s, %s)", getVar(node.Fun, "ds.WriteRespFuncRef"), args[0], args[1],
	)
	ctx.Emit(syncWrap(call, node.Line))

	return "", "", nil
}

func callExprBlock(
	ctx *transpileContext,
	node CallExprNode,
	retType string,
	funcMeta transpilers.FuncMetadata,
) (string, string, error) {
	args, retVarName, err := argsListBlock(
		ctx, node.Args, funcMeta.Args, node.Fun, node, retType,
	)
	if err != nil {
		return "", "", err
	}

	allArgs := append([]string{fmt.Sprintf("%d", node.Line)}, args...)
	typeParam := callExprTypeParam(funcMeta, retType)
	ctx.EmitSuspend(funcCallBlock(node.Fun, allArgs, typeParam))

	if retVarName == "" {
		return "", "", nil
	}

	return getVar(retVarName, retType), retType, nil
}

func callExprImpure(
	ctx *transpileContext,
	node CallExprNode,
	retType string,
	funcMeta transpilers.FuncMetadata,
) (string, string, error) {
	args, retVarName, err := argsListImpure(
		ctx, node.Args, funcMeta.Args, node.Fun, node, retType,
	)
	if err != nil {
		return "", "", err
	}

	ctx.EmitSuspend(funcCallImpure(
		node.Fun, args, callExprTypeParam(funcMeta, retType), retVarName, node.Line,
	))

	if retVarName == "" {
		return "", "", nil
	}

	return getVar(retVarName, retType), retType, nil
}

func callExprPure(
	ctx *transpileContext,
	node CallExprNode,
	retType string,
	funcMeta transpilers.FuncMetadata,
) (string, string, error) {
	args, err := argsListPure(ctx, node.Args, funcMeta.Args, node.Fun, node)
	if err != nil {
		return "", "", err
	}

	callStr := funcCallPure(node.Fun, args, callExprTypeParam(funcMeta, retType))

	if retType == "" {
		ctx.Emit(callStr)
		return "", "", nil
	}

	return callStr, retType, nil
}

func callExprTypeParam(funcMeta transpilers.FuncMetadata, retType string) string {
	if funcMeta.TypeArg != "" {
		return retType
	}

	return ""
}

func argsListProgram(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	argNames []string,
	funcName string,
	node CallExprNode,
) ([]string, error) {
	args, err := argsListPure(ctx, argNodes, argTypes, funcName, node)
	if err != nil {
		return nil, err
	}

	var entries []string
	for i, arg := range args {
		entries = append(entries, fmt.Sprintf(
			"%s: %s",
			strconv.Quote(argNames[i]),
			arg,
		))
	}

	return entries, nil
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
		funcLitArgs = append(funcLitArgs, retFunc(retVarName, retType))
	}

	return funcLitArgs, retVarName, nil
}

func argsListImpure(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
	retType string,
) ([]string, string, error) {
	args, err := argsListPure(ctx, argNodes, argTypes, funcName, node)
	if err != nil {
		return nil, "", err
	}

	var retVarName string
	if retType != "" {
		retVarName = retVar(node.Position, 0)
	}

	return args, retVarName, nil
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
					funcName, i+1, argTypes[i], argType,
				),
				Node: &node,
			}
		}

		args = append(args, argNodeStr)
	}

	return args, nil
}

func createTaskStmt(ctx *transpileContext, node CreateTaskStmtNode) error {
	call := node.Call

	metaOptional, err := ctx.funcMeta(call.Fun)
	if err != nil {
		return &transpilers.TranspileError{
			Message: err.Error(),
			Node:    &node,
		}
	}

	if !metaOptional.Ok {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("%s is not defined", call.Fun),
			Node:    &node,
		}
	}

	funcMeta := metaOptional.Metadata

	if funcMeta.FuncType != transpilers.FuncTypeProgram {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"cannot spawn %s, only flow functions can be spawned with create_task",
				call.Fun,
			),
			Node: &node,
		}
	}

	entries, err := argsListProgram(
		ctx, call.Args, funcMeta.Args, funcMeta.ArgNames, call.Fun, call,
	)
	if err != nil {
		return err
	}

	tempVar := retVar(node.Line, 0)
	ctx.EmitSuspend(funcCallProgram(call.Fun, entries, tempVar, node.Line))

	return nil
}

func queueExpr(ctx *transpileContext, node QueueExprNode) (string, string, error) {
	retVarName := retVar(node.Position, 0)

	elemType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	chanType := fmt.Sprintf("ds.ChanRef[%s]", elemType)
	ctx.EmitSuspend(chanCreateWrap(retVarName, node.Line))

	return getVar(retVarName, chanType), chanType, nil
}

func queueGetExpr(ctx *transpileContext, node QueueGetNode) (string, string, error) {
	chanType, exists := ctx.VarType(node.Queue)
	if !exists {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Queue),
			Node:    &node,
		}
	}

	if !isChanRef(chanType) {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.ChanRef type for get() but got %s", chanType,
			),
			Node: &node,
		}
	}

	elemType, err := chanElemType(chanType)
	if err != nil {
		return "", "", err
	}

	retVarName := retVar(node.Position, 0)

	ctx.EmitSuspend(
		recvWrap(node.Queue, chanType, elemType, retVarName, node.Line),
	)

	return getVar(retVarName, elemType), elemType, nil
}

func lockExpr(ctx *transpileContext, node LockExprNode) (string, string, error) {
	retVarName := retVar(node.Position, 0)

	ctx.EmitSuspend(mutexCreateWrap(retVarName, node.Line))

	return getVar(retVarName, "ds.MutexRef"), "ds.MutexRef", nil
}

func queuePutStmt(ctx *transpileContext, node QueuePutStmtNode) error {
	chanType, exists := ctx.VarType(node.Queue)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Queue),
			Node:    &node,
		}
	}

	if !isChanRef(chanType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.ChanRef type for put() but got %s", chanType,
			),
			Node: &node,
		}
	}

	valueStr, valueType, err := expr(ctx, node.Value)
	if err != nil {
		return err
	}

	elemType, err := chanElemType(chanType)
	if err != nil {
		return err
	}

	if notSameType(valueType, elemType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"send type %s does not match channel element type %s",
				valueType,
				elemType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(sendWrap(node.Queue, chanType, valueStr, node.Line))
	return nil
}

func addTaskGroupStmt(ctx *transpileContext, node AddTaskGroupStmtNode) error {
	varType, exists := ctx.VarType(node.Group)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Group),
			Node:    &node,
		}
	}

	if varType != "ds.WgRef" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.WgRef type for add() but got %s", varType,
			),
			Node: &node,
		}
	}

	valueStr, valueType, err := expr(ctx, node.Value)
	if err != nil {
		return err
	}

	if valueType != "int" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected int type for add() argument but got %s", valueType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(waitGroupAddWrap(node.Group, valueStr, node.Line))
	return nil
}

func waitTaskGroupStmt(ctx *transpileContext, node WaitTaskGroupStmtNode) error {
	varType, exists := ctx.VarType(node.Group)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Group),
			Node:    &node,
		}
	}

	if varType != "ds.WgRef" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.WgRef type for wait() but got %s", varType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(waitWrapBlock(node.Group, node.Line))
	return nil
}

func waitGroupExpr(
	ctx *transpileContext,
	node WaitGroupExprNode,
) (string, string, error) {
	retVarName := retVar(node.Position, 0)

	ctx.EmitSuspend(waitGroupCreateWrap(retVarName, "0", node.Line))

	return getVar(retVarName, "ds.WgRef"), "ds.WgRef", nil
}

func doneTaskGroupStmt(ctx *transpileContext, node DoneTaskGroupStmtNode) error {
	varType, exists := ctx.VarType(node.Group)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Group),
			Node:    &node,
		}
	}

	if varType != "ds.WgRef" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.WgRef type for done() but got %s", varType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(doneWrapBlock(node.Group, node.Line))
	return nil
}

func lockStmtDython(ctx *transpileContext, node LockStmtNode) error {
	varType, exists := ctx.VarType(node.Ident)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Ident),
			Node:    &node,
		}
	}

	if varType != "ds.MutexRef" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.MutexRef type for lock() but got %s", varType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(acquireWrapBlock(node.Ident, node.Line))
	return nil
}

func unlockStmtDython(ctx *transpileContext, node UnlockStmtNode) error {
	varType, exists := ctx.VarType(node.Ident)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Ident),
			Node:    &node,
		}
	}

	if varType != "ds.MutexRef" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.MutexRef type for unlock() but got %s", varType,
			),
			Node: &node,
		}
	}

	ctx.EmitSuspend(releaseWrapBlock(node.Ident, node.Line))
	return nil
}

func isinstance(
	ctx *transpileContext,
	node IsInstanceNode,
) (string, string, error) {
	valueExpr, _, err := expr(ctx, node.Value)
	if err != nil {
		return "", "", err
	}

	checkType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	return isinstanceCondn(valueExpr, checkType), "bool", nil
}

func listLiteral(ctx *transpileContext, node ListLiteralNode) (string, string, error) {
	if len(node.Elems) == 0 {
		return "[]", "list", nil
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
		} else if notSameType(eType, elemType) {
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

func dictLiteral(ctx *transpileContext, node DictLiteralNode) (string, string, error) {
	if len(node.Keys) == 0 {
		return emptyDict(), "dict", nil
	}

	var entries []string
	var keyType string
	var valType string

	for i := range node.Keys {
		keyStr, kType, err := expr(ctx, node.Keys[i])
		if err != nil {
			return "", "", err
		}

		valStr, vType, err := expr(ctx, node.Values[i])
		if err != nil {
			return "", "", err
		}

		if i == 0 {
			keyType = kType
			valType = vType
		} else {
			if notSameType(kType, keyType) {
				return "", "", &transpilers.TranspileError{
					Message: fmt.Sprintf(
						"type %s on key does not match dict key type %s",
						kType,
						keyType,
					),
					Node: &node,
				}
			}

			if notSameType(vType, valType) {
				return "", "", &transpilers.TranspileError{
					Message: fmt.Sprintf(
						"type %s on value does not match dict value type %s",
						vType,
						valType,
					),
					Node: &node,
				}
			}
		}

		entries = append(entries, keyStr+": "+valStr)
	}

	return dict(entries), dictType(keyType, valType), nil
}

func chanElemType(typ string) (string, error) {
	if isChanRef(typ) {
		return typ[len("ds.ChanRef[") : len(typ)-1], nil
	}

	return "", fmt.Errorf("type %s is not a channel type", typ)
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

	if (lhs == "ds.ChanRef" && isChanRef(rhs)) ||
		(rhs == "ds.ChanRef" && isChanRef(lhs)) {
		return false
	}

	return true
}
