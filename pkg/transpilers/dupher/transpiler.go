package dupher

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

func Transpile(
	node ProgramNode, source string, dir string,
) (string, error) {
	program := packageDecl(*node.PackageDecl)

	importsMeta, err := LoadImports(node.Imports, dir)
	if err != nil {
		return "", &transpilers.TranspileError{
			Message: err.Error(),
			Node:    &node.Imports[0].Specs[0],
		}
	}

	if len(node.Decls) > 0 {
		program += dupherImport(node.Imports)
	}

	for _, declNode := range node.Decls {
		declNodeStr, err := decl(declNode, source, importsMeta)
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

func decl(
	node DeclNode,
	source string,
	importsMeta map[string]transpilers.ImportMetadata,
) (string, error) {
	switch declNode := node.(type) {
	case *FuncDeclNode:
		return funcDecl(*declNode, source, importsMeta)
	default:
		return "", &transpilers.TranspileError{
			Message: "unexpected DeclNode type",
			Node:    node,
		}
	}
}

func funcDecl(
	node FuncDeclNode,
	source string,
	importsMeta map[string]transpilers.ImportMetadata,
) (string, error) {
	ctx := newTranspileContext(importsMeta)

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
		ctx, node.Body, 2, readParamsStmts, nil, "", node.Body.Line,
	)
	if err != nil {
		return "", err
	}

	funcName := trimSpecSuffix(node.Name)

	return flowFunc(funcName, bodyNodeStr, source), nil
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
		if typeNode.Name == "error" {
			return "*string", nil
		}

		if typeNode.Name == "sync.WaitGroup" {
			return "ds.WgRef", nil
		}

		if typeNode.Name == "sync.Mutex" {
			return "ds.MutexRef", nil
		}

		return typeNode.Name, nil
	case *ChanTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("ds.ChanRef[%s]", elemType), nil
	case *SliceTypeNode:
		elemType, err := type_(typeNode.Elem)
		if err != nil {
			return "", err
		}

		return sliceType(elemType), nil
	case *MapTypeNode:
		keyType, err := type_(typeNode.Key)
		if err != nil {
			return "", err
		}

		valType, err := type_(typeNode.Value)
		if err != nil {
			return "", err
		}

		return mapType(keyType, valType), nil
	case *TupleTypeNode:
		return "", &transpilers.TranspileError{
			Message: "tuple type not expected",
			Node:    node,
		}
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

		for _, emitted := range ctx.DrainStmts() {
			result = append(result, indentStmt(depth, emitted))
		}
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
			ctx.Emit(exprStr)
		}
		return nil
	case *GoStmtNode:
		return goStmt(ctx, *stmtNode)
	case *SendStmtNode:
		return sendStmt(ctx, *stmtNode)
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
		return selectStmt(ctx, *stmtNode, depth)
	case *ReturnStmtNode:
		return return_(ctx, *stmtNode)
	case *ReturnTupleStmtNode:
		return returnTuple(ctx, *stmtNode)
	case *AddTaskGroupStmtNode:
		return addTaskGroupStmt(ctx, *stmtNode)
	case *DoneTaskGroupStmtNode:
		return doneTaskGroupStmt(ctx, *stmtNode)
	case *WaitTaskGroupStmtNode:
		return waitTaskGroupStmt(ctx, *stmtNode)
	case *LockStmtNode:
		return lockStmt(ctx, *stmtNode)
	case *UnlockStmtNode:
		return unlockStmt(ctx, *stmtNode)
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
		if isSyncWaitGroup(node.Type) {
			ctx.EmitSuspend(waitGroupCreateWrap(node.Name, "0", node.Line))

			return nil
		}

		if isSyncMutex(node.Type) {
			ctx.EmitSuspend(mutexCreateWrap(node.Name, node.Line))

			return nil
		}

		if _, ok := node.Type.(*ChanTypeNode); ok {
			ctx.EmitSuspend(chanCreateWrap(node.Name, node.Line))
			return nil
		}

		ctx.Emit(syncWrap(setVar(node.Name, zeroVal(varType)), node.Line))
		return nil
	}

	if chanInit, ok := node.Init.(*ChanExprNode); ok {
		initElemType, err := type_(chanInit.Type)
		if err != nil {
			return err
		}

		initChanType := fmt.Sprintf("ds.ChanRef[%s]", initElemType)

		if notSameType(initChanType, varType) {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on lhs does not match type %s on rhs",
					varType,
					initChanType,
				),
				Node: &node,
			}
		}

		ctx.EmitSuspend(chanCreateWrap(node.Name, node.Line))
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
	if chanInit, ok := node.Init.(*ChanExprNode); ok {
		elemType, err := type_(chanInit.Type)
		if err != nil {
			return err
		}

		ctx.DefineVar(node.Name, fmt.Sprintf("ds.ChanRef[%s]", elemType))
		ctx.EmitSuspend(chanCreateWrap(node.Name, node.Line))
		return nil
	}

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

	ctx.DefineVar(node.Name, initType)

	ctx.Emit(syncWrap(
		setVarMaybeVolatile(node.Name, initNodeStr, initType), node.Line,
	))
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

	ctx.DefineVar(node.Lhs, rhsType)

	ctx.Emit(syncWrap(
		setVarMaybeVolatile(node.Lhs, rhsNodeStr, rhsType), node.Line,
	))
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
		ctx.DefineVar(name, initType[i])

		ctx.Emit(syncWrap(
			setVarMaybeVolatile(name, initNodeStr[i], initType[i]), node.Line,
		))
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
		ctx.DefineVar(name, rhsType[i])

		ctx.Emit(syncWrap(
			setVarMaybeVolatile(name, rhsNodeStr[i], rhsType[i]), node.Line,
		))
	}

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

		ctx.Emit(retWrap("", node.Line))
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
	if ctx.ReturnType() != "" && notSameType(retType, ctx.ReturnType()) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type %s on return expression does not match type %s for return",
				retType,
				ctx.ReturnType(),
			),
			Node: &node,
		}
	}

	for i, retExpr := range retNodeStrs {
		varName := fmt.Sprintf("__return_%d__", i)
		ctx.Emit(syncWrap(setVar(varName, retExpr), node.Line))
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
		var chanName, assignName string
		switch op := caseNode.Op.(type) {
		case *ChanRecvOpNode:
			chanName = op.Chan
		case *ChanRecvAssignOpNode:
			chanName = op.Chan
			assignName = op.Name
		default:
			return nil, nil, nil, nil, &transpilers.TranspileError{
				Message: "unexpected channel operation in select case",
				Node:    caseNode.Op,
			}
		}

		chanType, exists := ctx.VarType(chanName)
		if !exists {
			return nil, nil, nil, nil, &transpilers.TranspileError{
				Message: fmt.Sprintf("symbol %s does not exist", chanName),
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

		chanVars = append(chanVars, chanName)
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

	watch := ctx.BeginVolatileReadsWatch()

	blockStr, err := blockWrap(ctx, node.Body, depth+2, nil, after, labelName, node.Line)
	if err != nil {
		return err
	}

	err = ctx.EndVolatileReadsWatch(watch)
	if err != nil {
		return err
	}

	ctx.Emit(blockStr)
	return nil
}

func forExprStmt(ctx *transpileContext, node ForStmtNode, depth int) error {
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

	ctx.DefineVar(node.Range.Key, "int")
	if node.Range.Value != nil {
		ctx.DefineVar(*node.Range.Value, elemType)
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

	watch := ctx.BeginVolatileReadsWatch()

	loopBodyStr, err := blockWrap(ctx, node.Body, depth+3, before, after, "", node.Line)
	if err != nil {
		return err
	}

	err = ctx.EndVolatileReadsWatch(watch)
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

	ctx.Emit(blockStr)
	return nil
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
		return chanRecvExpr(ctx, *exprNode)
	case *CallExprNode:
		return callExpr(ctx, *exprNode)
	case *ChanExprNode:
		return chanExpr(ctx, *exprNode)
	case *SliceLiteralNode:
		return sliceLiteral(ctx, *exprNode)
	case *MapLiteralNode:
		return mapLiteral(ctx, *exprNode)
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
	default:
		return nil, nil, &transpilers.TranspileError{
			Message: "expected function call with tuple return type",
			Node:    node,
		}
	}
}

func ident(ctx *transpileContext, node IdentNode) (string, string, error) {
	if node.Name == "nil" {
		return "nil", "nil", nil
	}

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
		return stringLit(node.Value), "string", nil
	case LIT_INT:
		return node.Value, "int", nil
	case LIT_FLOAT:
		return node.Value, "float64", nil
	case LIT_BOOL:
		return node.Value, "bool", nil
	case LIT_DURATION:
		return node.Value, "time.Duration", nil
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

	if node.Op == "*" && ((xType == "int" && yType == "time.Duration") ||
		(xType == "time.Duration" && yType == "int")) {
		return binaryOp(xStr, node.Op, yStr), "time.Duration", nil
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
	calleeType, _ := ctx.VarType(node.Fun)
	if node.Package == "" && calleeType == "ds.WriteRespFuncRef" {
		return callExprWriteResp(ctx, node)
	}

	pkgMeta, ok := ctx.packageMeta(node.Package)
	if !ok {
		return nil, nil, &transpilers.TranspileError{
			Message: "package not found",
			Node:    &node,
		}
	}

	funcMeta, ok := pkgMeta.Funcs[node.Fun]
	if !ok {
		funcMeta, ok = pkgMeta.Funcs[trimSpecSuffix(node.Fun)]
		if !ok {
			return nil, nil, &transpilers.TranspileError{
				Message: "symbol not found",
				Node:    &node,
			}
		}
	}

	if funcMeta.Err != "" {
		return nil, nil, &transpilers.TranspileError{
			Message: funcMeta.Err,
			Node:    &node,
		}
	}

	retTypes, funcNameStr, err := callExprFuncNameAndRetTypes(
		node, funcMeta,
	)
	if err != nil {
		return nil, nil, err
	}

	switch funcMeta.FuncType {
	case transpilers.FuncTypeProgram:
		return callExprProgram(ctx, node, retTypes, funcMeta)

	case transpilers.FuncTypeBlock:
		return callExprBlock(ctx, node, retTypes, funcNameStr, funcMeta)

	case transpilers.FuncTypeImpure:
		return callExprImpure(ctx, node, retTypes, funcNameStr, funcMeta)

	case transpilers.FuncTypePure:
		return callExprPure(ctx, node, retTypes, funcNameStr, funcMeta)

	default:
		return nil, nil, &transpilers.TranspileError{
			Message: "unknown function type",
			Node:    &node,
		}
	}
}

func callExprFuncNameAndRetTypes(
	node CallExprNode,
	funcMeta transpilers.FuncMetadata,
) ([]string, string, error) {
	if node.TypeParam == nil {
		if funcMeta.TypeArg != "" {
			return nil, "", &transpilers.TranspileError{
				Message: fmt.Sprintf("%s requires a type parameter", node.Fun),
				Node:    &node,
			}
		}

		return funcMeta.Ret, funcMeta.ImplName, nil
	}

	if funcMeta.TypeArg == "" {
		return nil, "", &transpilers.TranspileError{
			Message: fmt.Sprintf("type parameter not supported for %s", node.Fun),
			Node:    &node,
		}
	}

	typeParamStr, err := type_(node.TypeParam)
	if err != nil {
		return nil, "", err
	}

	resolvedRet := make([]string, len(funcMeta.Ret))
	for i, metaRetType := range funcMeta.Ret {
		if metaRetType == funcMeta.TypeArg {
			resolvedRet[i] = typeParamStr
		} else {
			resolvedRet[i] = metaRetType
		}
	}

	return resolvedRet, genericFuncName(funcMeta.ImplName, typeParamStr), nil
}

func callExprProgram(
	ctx *transpileContext,
	node CallExprNode,
	retTypes []string,
	funcMeta transpilers.FuncMetadata,
) ([]string, []string, error) {
	funcName := funcMeta.ImplName

	entries, err := argsListProgram(
		ctx, node.Args, funcMeta.Args, funcMeta.ArgNames, funcName, node,
	)
	if err != nil {
		return nil, nil, err
	}

	spawnIdVar := retVar(node.Position, 0)
	ctx.EmitSuspend(funcCallProgram(funcName, entries, spawnIdVar, node.Line))

	var retEntries []string
	var getVarExprs []string
	for i, retType := range retTypes {
		retVarName := retVar(node.Position, i+1)
		retEntries = append(
			retEntries, joinRetEntry(retVarName, retType, i),
		)
		getVarExprs = append(getVarExprs, getVar(retVarName, retType))
	}

	ctx.Emit(joinWrap(spawnIdVar, retEntries, node.Line))

	return getVarExprs, retTypes, nil
}

func callExprWriteResp(
	ctx *transpileContext,
	node CallExprNode,
) ([]string, []string, error) {
	if ctx.IsInvalidatedVolatile(node.Fun) {
		return nil, nil, &transpilers.TranspileError{
			Message: fmt.Sprintf("cannot hold %s across await point", node.Fun),
			Node:    &node,
		}
	}

	ctx.RecordVolatileRead(node.Fun, &node)

	args, err := argsListPure(
		ctx, node.Args, []string{"int", "[]byte"}, node.Fun, node,
	)
	if err != nil {
		return nil, nil, err
	}

	call := fmt.Sprintf(
		"%s(%s, %s)", getVar(node.Fun, "ds.WriteRespFuncRef"), args[0], args[1],
	)
	ctx.Emit(syncWrap(call, node.Line))

	return nil, nil, nil
}

func callExprBlock(
	ctx *transpileContext,
	node CallExprNode,
	retTypes []string,
	funcName string,
	funcMeta transpilers.FuncMetadata,
) ([]string, []string, error) {
	args, retVarNames, err := argsListBlock(
		ctx, node.Args, funcMeta.Args, node.Fun, node, retTypes,
	)
	if err != nil {
		return nil, nil, err
	}

	allArgs := append([]string{fmt.Sprintf("%d", node.Line)}, args...)
	ctx.EmitSuspend(funcCallBlock(node.Package, funcName, allArgs))

	if len(retVarNames) == 0 {
		return []string{}, []string{}, nil
	}

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func callExprImpure(
	ctx *transpileContext,
	node CallExprNode,
	retTypes []string,
	funcName string,
	funcMeta transpilers.FuncMetadata,
) ([]string, []string, error) {
	args, retVarNames, err := argsListImpure(
		ctx, node.Args, funcMeta.Args, node.Fun, node, retTypes,
	)
	if err != nil {
		return nil, nil, err
	}

	ctx.EmitSuspend(funcCallImpure(
		node.Package, funcName, args, retVarNames, node.Line,
	))

	if len(retVarNames) == 0 {
		return []string{}, []string{}, nil
	}

	var getVarExprs []string
	for i, varName := range retVarNames {
		getVarExprs = append(getVarExprs, getVar(varName, retTypes[i]))
	}

	return getVarExprs, retTypes, nil
}

func callExprPure(
	ctx *transpileContext,
	node CallExprNode,
	retTypes []string,
	funcName string,
	funcMeta transpilers.FuncMetadata,
) ([]string, []string, error) {
	args, err := argsListPure(ctx, node.Args, funcMeta.Args, node.Fun, node)
	if err != nil {
		return nil, nil, err
	}

	callStr := funcCallPure(node.Package, funcName, args)

	if len(retTypes) == 0 {
		ctx.Emit(callStr)
		return []string{}, []string{}, nil
	}

	return []string{callStr}, retTypes, nil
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

func argsListImpure(
	ctx *transpileContext,
	argNodes []ExprNode,
	argTypes []string,
	funcName string,
	node CallExprNode,
	retTypes []string,
) ([]string, []string, error) {
	args, err := argsListPure(ctx, argNodes, argTypes, funcName, node)
	if err != nil {
		return nil, nil, err
	}

	var retVarNames []string
	for i := range retTypes {
		retVarNames = append(retVarNames, retVar(node.Position, i))
	}

	return args, retVarNames, nil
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
					funcName, i+1, argTypes[i], argType,
				),
				Node: &node,
			}
		}

		args = append(args, argNodeStr)
	}

	return args, nil
}

func goStmt(ctx *transpileContext, node GoStmtNode) error {
	call := node.Call
	funcName := trimSpecSuffix(call.Fun)

	pkgMeta, ok := ctx.packageMeta(call.Package)
	if !ok {
		return &transpilers.TranspileError{
			Message: "package not found",
			Node:    &node,
		}
	}

	funcMeta, ok := pkgMeta.Funcs[funcName]
	if !ok {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s not found", funcName),
			Node:    &node,
		}
	}

	if funcMeta.FuncType != transpilers.FuncTypeProgram {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"cannot spawn %s, only flow functions can be spawned with the go keyword",
				funcName,
			),
			Node: &node,
		}
	}

	entries, err := argsListProgram(
		ctx, call.Args, funcMeta.Args, funcMeta.ArgNames, funcName, call,
	)
	if err != nil {
		return err
	}

	tempVar := retVar(node.Line, 0)
	ctx.EmitSuspend(funcCallProgram(funcName, entries, tempVar, node.Line))

	return nil
}

func chanExpr(ctx *transpileContext, node ChanExprNode) (string, string, error) {
	retVarName := retVar(node.Position, 0)

	elemType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	chanType := fmt.Sprintf("ds.ChanRef[%s]", elemType)
	ctx.EmitSuspend(chanCreateWrap(retVarName, node.Line))

	return getVar(retVarName, chanType), chanType, nil
}

func chanRecvExpr(ctx *transpileContext, node ChanRecvNode) (string, string, error) {
	chanType, exists := ctx.VarType(node.Chan)
	if !exists {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Chan),
			Node:    &node,
		}
	}

	if !isChanRef(chanType) {
		return "", "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.ChanRef type for receive but got %s", chanType,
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
		recvWrap(node.Chan, chanType, elemType, retVarName, node.Line),
	)

	return getVar(retVarName, elemType), elemType, nil
}

func sendStmt(ctx *transpileContext, node SendStmtNode) error {
	chanType, exists := ctx.VarType(node.Chan)
	if !exists {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Chan),
			Node:    &node,
		}
	}

	if !isChanRef(chanType) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"expected ds.ChanRef type for send but got %s", chanType,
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

	ctx.EmitSuspend(sendWrap(node.Chan, chanType, valueStr, node.Line))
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

	valueStr, valueType, err := expr(ctx, node.Task)
	if err != nil {
		return err
	}

	if valueType != "int" {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("Add expects int argument but got %s", valueType),
			Node:    &node,
		}
	}

	ctx.EmitSuspend(waitGroupAddWrap(node.Group, valueStr, node.Line))
	return nil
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

	ctx.EmitSuspend(doneWrap(node.Group, node.Line))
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

	ctx.EmitSuspend(waitWrap(node.Group, node.Line))
	return nil
}

func lockStmt(ctx *transpileContext, node LockStmtNode) error {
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

	ctx.EmitSuspend(acquireWrap(node.Ident, node.Line))
	return nil
}

func unlockStmt(ctx *transpileContext, node UnlockStmtNode) error {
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

	ctx.EmitSuspend(releaseWrap(node.Ident, node.Line))
	return nil
}

func sliceLiteral(ctx *transpileContext, node SliceLiteralNode) (string, string, error) {
	elemType, err := type_(node.Type)
	if err != nil {
		return "", "", err
	}

	sliceType := sliceType(elemType)

	result := sliceLitPrefix(elemType)

	for idx, elemNode := range node.Elems {
		elemNodeStr, elemExprType, err := expr(ctx, elemNode)
		if err != nil {
			return "", "", err
		}

		if notSameType(elemExprType, elemType) {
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
			result += elemWithComma(elemNodeStr)
		} else {
			result += elemNodeStr
		}
	}

	result += "}"

	return result, sliceType, nil
}

func mapLiteral(ctx *transpileContext, node MapLiteralNode) (string, string, error) {
	keyType, err := type_(node.KeyType)
	if err != nil {
		return "", "", err
	}

	valType, err := type_(node.ValueType)
	if err != nil {
		return "", "", err
	}

	mapType := mapType(keyType, valType)

	result := mapLitPrefix(keyType, valType)

	for idx := range node.Keys {
		keyNodeStr, keyExprType, err := expr(ctx, node.Keys[idx])
		if err != nil {
			return "", "", err
		}

		if notSameType(keyExprType, keyType) {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on key does not match map key type %s",
					keyExprType,
					keyType,
				),
				Node: &node,
			}
		}

		valNodeStr, valExprType, err := expr(ctx, node.Values[idx])
		if err != nil {
			return "", "", err
		}

		if notSameType(valExprType, valType) {
			return "", "", &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on value does not match map value type %s",
					valExprType,
					valType,
				),
				Node: &node,
			}
		}

		entry := keyNodeStr + ": " + valNodeStr

		if idx < len(node.Keys)-1 {
			result += elemWithComma(entry)
		} else {
			result += entry
		}
	}

	result += "}"

	return result, mapType, nil
}

func isChanRef(typ string) bool {
	return strings.HasPrefix(typ, "ds.ChanRef[")
}

func chanElemType(typ string) (string, error) {
	if isChanRef(typ) {
		return typ[len("ds.ChanRef[") : len(typ)-1], nil
	}

	return "", fmt.Errorf("type %s is not a channel type", typ)
}

func notSameType(lhs, rhs string) bool {
	if lhs == rhs || rhs == "any" || (lhs == "nil" && isNilable(rhs)) {
		return false
	}

	if (lhs == "ds.ChanRef" && isChanRef(rhs)) ||
		(rhs == "ds.ChanRef" && isChanRef(lhs)) {
		return false
	}

	return true
}

func isNilable(typ string) bool {
	return typ == "*string" ||
		strings.HasPrefix(typ, "[]") ||
		strings.HasPrefix(typ, "map[")
}

func isSyncWaitGroup(node TypeNode) bool {
	if basic, ok := node.(*BasicTypeNode); ok {
		return basic.Name == "sync.WaitGroup"
	}
	return false
}

func isSyncMutex(node TypeNode) bool {
	if basic, ok := node.(*BasicTypeNode); ok {
		return basic.Name == "sync.Mutex"
	}
	return false
}
