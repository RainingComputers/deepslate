package py

import (
	"fmt"
	"strings"
)

type TranspileError struct {
	Message string
	Node    Node
}

func (e *TranspileError) Error() string {
	if e.Node != nil {
		pos, line, col := e.Node.Loc()
		return fmt.Sprintf(
			"transpile error at position %d (line %d, col %d): %s",
			pos,
			line,
			col,
			e.Message,
		)
	}
	return fmt.Sprintf("transpile error: %s", e.Message)
}

type transpileContext struct {
	varTypes map[string]string
	retType  string
	stmts    []string
	depth    int
}

func Transpile(node ProgramNode) (string, error) {
	if len(node.Decls) == 0 {
		return "", nil
	}

	var result strings.Builder

	result.WriteString("from deepslate import blocks as ds\n")

	for _, decl := range node.Decls {
		funcDecl, ok := decl.(*FuncDeclNode)
		if !ok {
			continue
		}

		funcCode, err := transpileFunc(*funcDecl)
		if err != nil {
			return "", err
		}

		result.WriteString(funcCode)
	}

	return result.String(), nil
}

func transpileFunc(node FuncDeclNode) (string, error) {
	ctx := &transpileContext{
		varTypes: make(map[string]string),
		depth:    2,
	}

	for _, param := range node.Params {
		paramType, err := typeToString(param.Type)
		if err != nil {
			return "", err
		}
		ctx.varTypes[param.Name] = paramType
	}

	if node.Result != nil {
		retType, err := typeToString(node.Result)
		if err != nil {
			return "", err
		}
		ctx.retType = retType
	}

	bodyStmts, err := block(ctx, node.Body)
	if err != nil {
		return "", err
	}

	var params strings.Builder
	for i, param := range node.Params {
		if i > 0 {
			params.WriteString(", ")
		}
		paramType, _ := typeToString(param.Type)
		params.WriteString(fmt.Sprintf("%s: %s", param.Name, paramType))
	}

	var retTypeStr string
	if node.Result != nil {
		retTypeStr = " -> ProgramBlock"
	} else {
		retTypeStr = " -> ProgramBlock"
	}

	bodyStr := bodyWrap(bodyStmts, 1, "")

	return fmt.Sprintf(
		"def %s(%s)%s:\n    return ds.program(%s)\n",
		node.Name,
		params.String(),
		retTypeStr,
		bodyStr,
	), nil
}

func block(ctx *transpileContext, node BlockNode) ([]string, error) {
	var stmts []string
	for _, stmt := range node.Stmts {
		stmtStrs, err := statement(ctx, stmt)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmtStrs...)
	}
	return stmts, nil
}

func statement(ctx *transpileContext, node StmtNode) ([]string, error) {
	switch n := node.(type) {
	case *VarDeclNode:
		return varDecl(ctx, *n)
	case *AssignStmtNode:
		return assignStmt(ctx, *n)
	case *AssignTupleStmtNode:
		return assignTupleStmt(ctx, *n)
	case *ExprStmtNode:
		return exprStmt(ctx, *n)
	case *IfStmtNode:
		return ifStmt(ctx, *n)
	case *ForStmtNode:
		return forStmt(ctx, *n)
	case *WhileStmtNode:
		return whileStmt(ctx, *n)
	case *MatchStmtNode:
		return matchStmt(ctx, *n)
	case *ReturnStmtNode:
		return returnStmt(ctx, *n)
	case *ReturnTupleStmtNode:
		return returnTupleStmt(ctx, *n)
	case *CreateTaskStmtNode:
		return createTaskStmt(ctx, *n)
	case *QueuePutStmtNode:
		return queuePutStmt(ctx, *n)
	default:
		return nil, &TranspileError{
			Message: fmt.Sprintf("unexpected statement type: %T", node),
			Node:    node,
		}
	}
}

func varDecl(ctx *transpileContext, node VarDeclNode) ([]string, error) {
	varType, err := typeToString(node.Type)
	if err != nil {
		return nil, err
	}

	ctx.varTypes[node.Name] = varType

	if node.Init == nil {
		zeroValue := zeroVal(varType)
		return []string{
			indentStmt(
				ctx.depth,
				syncWrap(setVar(node.Name, fmt.Sprintf("(%s)", zeroValue))),
			),
		}, nil
	}

	exprStr, exprType, err := expr(ctx, node.Init)
	if err != nil {
		return nil, err
	}

	if exprType != varType {
		return nil, &TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				varType,
				exprType,
			),
			Node: &node,
		}
	}

	// Wrap literals and list literals in parentheses
	if _, ok := node.Init.(*BasicLitNode); ok {
		exprStr = fmt.Sprintf("(%s)", exprStr)
	} else if _, ok := node.Init.(*ListLiteralNode); ok {
		exprStr = fmt.Sprintf("(%s)", exprStr)
	}

	return []string{
		indentStmt(ctx.depth, syncWrap(setVar(node.Name, exprStr))),
	}, nil
}

func assignStmt(ctx *transpileContext, node AssignStmtNode) ([]string, error) {
	exprStr, exprType, err := expr(ctx, node.Rhs)
	if err != nil {
		return nil, err
	}

	varType, exists := ctx.varTypes[node.Lhs]
	if !exists {
		ctx.varTypes[node.Lhs] = exprType
		varType = exprType
	}

	if exprType != varType {
		return nil, &TranspileError{
			Message: fmt.Sprintf(
				"type %s on lhs does not match type %s on rhs",
				varType,
				exprType,
			),
			Node: &node,
		}
	}

	// Wrap literals and list literals in parentheses
	if _, ok := node.Rhs.(*BasicLitNode); ok {
		exprStr = fmt.Sprintf("(%s)", exprStr)
	} else if _, ok := node.Rhs.(*ListLiteralNode); ok {
		exprStr = fmt.Sprintf("(%s)", exprStr)
	}

	return []string{
		indentStmt(ctx.depth, syncWrap(setVar(node.Lhs, exprStr))),
	}, nil
}

func assignTupleStmt(ctx *transpileContext, node AssignTupleStmtNode) ([]string, error) {
	var result []string

	switch rhs := node.Rhs.(type) {
	case *JsonMarshalNode:
		valueExpr, _, err := expr(ctx, rhs.Value)
		if err != nil {
			return nil, err
		}

		if len(node.Lhs) != 2 {
			return nil, &TranspileError{
				Message: "json_marshal returns 2 values (bytes, error)",
				Node:    &node,
			}
		}

		retVar0 := retVar(node.Position, 0)
		retVar1 := retVar(node.Position, 1)

		ctx.varTypes[node.Lhs[0]] = "bytes"
		ctx.varTypes[node.Lhs[1]] = "error"

		result = append(result, indentStmt(
			ctx.depth,
			funcCall("json_marshal", []string{
				funcLit("", valueExpr),
				retFunc([]string{retVar0, retVar1}, []string{"bytes", "error"}),
			}),
		))

		result = append(result, indentStmt(
			ctx.depth,
			syncWrap(setVar(node.Lhs[0], getVar(retVar0, "bytes"))),
		))
		result = append(result, indentStmt(
			ctx.depth,
			syncWrap(setVar(node.Lhs[1], getVar(retVar1, "error"))),
		))

		return result, nil

	case *JsonUnmarshalNode:
		dataExpr, dataType, err := expr(ctx, rhs.Data)
		if err != nil {
			return nil, err
		}

		if dataType != "bytes" {
			return nil, &TranspileError{
				Message: fmt.Sprintf(
					"json_unmarshal expects bytes but got %s",
					dataType,
				),
				Node: &node,
			}
		}

		if len(node.Lhs) != 2 {
			return nil, &TranspileError{
				Message: "json_unmarshal returns 2 values (value, error)",
				Node:    &node,
			}
		}

		targetType, err := typeToString(rhs.TargetType)
		if err != nil {
			return nil, err
		}

		retVar0 := retVar(node.Position, 0)
		retVar1 := retVar(node.Position, 1)

		ctx.varTypes[node.Lhs[0]] = targetType
		ctx.varTypes[node.Lhs[1]] = "error"

		result = append(result, indentStmt(
			ctx.depth,
			funcCall("json_unmarshal", []string{
				funcLit("", dataExpr),
				retFunc([]string{retVar0, retVar1}, []string{targetType, "error"}),
			}),
		))

		result = append(result, indentStmt(
			ctx.depth,
			syncWrap(setVar(node.Lhs[0], getVar(retVar0, targetType))),
		))
		result = append(result, indentStmt(
			ctx.depth,
			syncWrap(setVar(node.Lhs[1], getVar(retVar1, "error"))),
		))

		return result, nil

	default:
		return nil, &TranspileError{
			Message: "tuple assignment only supported for json_marshal and json_unmarshal",
			Node:    &node,
		}
	}
}

func exprStmt(ctx *transpileContext, node ExprStmtNode) ([]string, error) {
	exprStr, _, err := expr(ctx, node.X)
	if err != nil {
		return nil, err
	}

	return []string{
		indentStmt(ctx.depth, syncWrap(exprStr)),
	}, nil
}

func ifStmt(ctx *transpileContext, node IfStmtNode) ([]string, error) {
	condStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return nil, err
	}

	if condType != "bool" {
		return nil, &TranspileError{
			Message: fmt.Sprintf(
				"type %s on expression does not match expected type bool for conditions",
				condType,
			),
			Node: &node,
		}
	}

	nestedCtx := &transpileContext{
		varTypes: ctx.varTypes,
		retType:  ctx.retType,
		depth:    ctx.depth + 1,
	}

	thenStmts, err := block(nestedCtx, node.Then)
	if err != nil {
		return nil, err
	}

	var elseBlock string
	if node.Elif != nil {
		elifStmts, err := ifStmt(nestedCtx, *node.Elif)
		if err != nil {
			return nil, err
		}
		elseBlock = bodyWrap(elifStmts, ctx.depth, "")
	} else if node.Else != nil {
		elseStmts, err := block(nestedCtx, *node.Else)
		if err != nil {
			return nil, err
		}
		elseBlock = bodyWrap(elseStmts, ctx.depth, "")
	} else {
		elseBlock = emptyBody()
	}

	thenBlock := bodyWrap(thenStmts, ctx.depth, "")

	return []string{
		indentStmt(ctx.depth, ifWrap(condStr, thenBlock, elseBlock)),
	}, nil
}

func forStmt(ctx *transpileContext, node ForStmtNode) ([]string, error) {
	iterExpr, iterType, err := expr(ctx, node.Iter)
	if err != nil {
		return nil, err
	}

	if !strings.HasPrefix(iterType, "list[") {
		return nil, &TranspileError{
			Message: fmt.Sprintf("for loop requires list type, got %s", iterType),
			Node:    &node,
		}
	}

	elemType := iterType[5 : len(iterType)-1]

	// Outer body context (depth + 1 for the wrapper ds.body)
	outerBodyCtx := &transpileContext{
		varTypes: ctx.varTypes,
		retType:  ctx.retType,
		depth:    ctx.depth + 1,
	}

	// Loop body context (depth + 2 for inside labeled body, if, then body)
	loopBodyCtx := &transpileContext{
		varTypes: ctx.varTypes,
		retType:  ctx.retType,
		depth:    ctx.depth + 2,
	}

	var stmts []string

	if node.Value != nil {
		ctx.varTypes[node.Key] = "int"
		ctx.varTypes[*node.Value] = elemType

		stmts = append(stmts, indentStmt(
			outerBodyCtx.depth,
			syncWrap(setVar(node.Key, "(0)")),
		))

		bodyStmts, err := block(loopBodyCtx, node.Body)
		if err != nil {
			return nil, err
		}

		bodyStmts = append([]string{
			indentStmt(
				loopBodyCtx.depth,
				syncWrap(
					setVar(*node.Value, subscript(iterExpr, getVar(node.Key, "int"))),
				),
			),
		}, bodyStmts...)

		bodyStmts = append(bodyStmts, indentStmt(
			loopBodyCtx.depth,
			syncWrap(setVar(node.Key, addOp(getVar(node.Key, "int")))),
		))
		bodyStmts = append(bodyStmts, indentStmt(
			loopBodyCtx.depth,
			gotoWrap(label(node.Position)),
		))

		loopBody := []string{
			indentStmt(
				ctx.depth+1,
				ifWrap(
					lenCompare(getVar(node.Key, "int"), iterExpr),
					bodyWrap(bodyStmts, ctx.depth+1, ""),
					emptyBody(),
				),
			),
		}

		stmts = append(
			stmts,
			indentStmt(
				outerBodyCtx.depth,
				bodyWrap(loopBody, outerBodyCtx.depth, label(node.Position)),
			),
		)

	} else {
		ctx.varTypes[node.Key] = "int"

		stmts = append(stmts, indentStmt(
			outerBodyCtx.depth,
			syncWrap(setVar(node.Key, "(0)")),
		))

		bodyStmts, err := block(loopBodyCtx, node.Body)
		if err != nil {
			return nil, err
		}

		bodyStmts = append(bodyStmts, indentStmt(
			loopBodyCtx.depth,
			syncWrap(setVar(node.Key, addOp(getVar(node.Key, "int")))),
		))
		bodyStmts = append(bodyStmts, indentStmt(
			loopBodyCtx.depth,
			gotoWrap(label(node.Position)),
		))

		loopBody := []string{
			indentStmt(
				ctx.depth+1,
				ifWrap(
					lenCompare(getVar(node.Key, "int"), iterExpr),
					bodyWrap(bodyStmts, ctx.depth+1, ""),
					emptyBody(),
				),
			),
		}

		stmts = append(stmts, indentStmt(outerBodyCtx.depth, bodyWrap(loopBody, outerBodyCtx.depth, label(node.Position))))
	}

	return []string{indentStmt(ctx.depth, bodyWrap(stmts, outerBodyCtx.depth, ""))}, nil
}

func whileStmt(ctx *transpileContext, node WhileStmtNode) ([]string, error) {
	condStr, condType, err := expr(ctx, node.Cond)
	if err != nil {
		return nil, err
	}

	if condType != "bool" {
		return nil, &TranspileError{
			Message: fmt.Sprintf(
				"type %s on expression does not match expected type bool for conditions",
				condType,
			),
			Node: &node,
		}
	}

	// Create nested context for loop body (depth + 2 for inside labeled body, if, then body)
	loopBodyCtx := &transpileContext{
		varTypes: ctx.varTypes,
		retType:  ctx.retType,
		depth:    ctx.depth + 2,
	}

	bodyStmts, err := block(loopBodyCtx, node.Body)
	if err != nil {
		return nil, err
	}

	bodyStmts = append(bodyStmts, indentStmt(
		loopBodyCtx.depth,
		gotoWrap(label(node.Position)),
	))

	loopBody := []string{
		indentStmt(
			ctx.depth+1,
			ifWrap(condStr, bodyWrap(bodyStmts, ctx.depth+1, ""), emptyBody()),
		),
	}

	return []string{
		indentStmt(ctx.depth, bodyWrap(loopBody, ctx.depth, label(node.Position))),
	}, nil
}

func matchStmt(ctx *transpileContext, node MatchStmtNode) ([]string, error) {
	exprStr, exprType, err := expr(ctx, node.Expr)
	if err != nil {
		return nil, err
	}

	var buildIf func(int, int) (string, error)
	buildIf = func(caseIdx int, depth int) (string, error) {
		if caseIdx >= len(node.Cases) {
			return emptyBody(), nil
		}

		caseNode := node.Cases[caseIdx]

		nestedCtx := &transpileContext{
			varTypes: ctx.varTypes,
			retType:  ctx.retType,
			depth:    depth + 1,
		}

		if caseNode.Default {
			caseStmts := []string{}
			for _, stmt := range caseNode.Body {
				stmts, err := statement(nestedCtx, stmt)
				if err != nil {
					return "", err
				}
				caseStmts = append(caseStmts, stmts...)
			}
			return bodyWrap(caseStmts, depth, ""), nil
		}

		patternStr, patternType, err := expr(ctx, caseNode.Pattern)
		if err != nil {
			return "", err
		}

		if patternType != exprType {
			return "", &TranspileError{
				Message: fmt.Sprintf(
					"type %s for case does not match type %s on match expression",
					patternType,
					exprType,
				),
				Node: &node,
			}
		}

		caseStmts := []string{}
		for _, stmt := range caseNode.Body {
			stmts, err := statement(nestedCtx, stmt)
			if err != nil {
				return "", err
			}
			caseStmts = append(caseStmts, stmts...)
		}

		// Determine depth for next case: increment if it's a non-default case (needs wrapping)
		// Don't increment for default case (no extra nesting)
		nextDepth := depth
		if caseIdx+1 < len(node.Cases) && !node.Cases[caseIdx+1].Default {
			nextDepth = depth + 1
		}

		elseBlock, err := buildIf(caseIdx+1, nextDepth)
		if err != nil {
			return "", err
		}

		// Wrap nested if-blocks in ds.body() when used as else clause
		// But don't wrap if the next case is a default case (already wrapped)
		if elseBlock != emptyBody() && caseIdx+1 < len(node.Cases) &&
			!node.Cases[caseIdx+1].Default {
			elseBlock = bodyWrap(
				[]string{indentStmt(nestedCtx.depth, elseBlock)},
				depth,
				"",
			)
		}

		return ifWrap(
			binaryOp(exprStr, "==", patternStr),
			bodyWrap(caseStmts, depth, ""),
			elseBlock,
		), nil
	}

	ifBlock, err := buildIf(0, ctx.depth)
	if err != nil {
		return nil, err
	}

	return []string{indentStmt(ctx.depth, ifBlock)}, nil
}

func returnStmt(ctx *transpileContext, node ReturnStmtNode) ([]string, error) {
	if node.Result == nil {
		return []string{
			indentStmt(ctx.depth, retWrap("None")),
		}, nil
	}

	exprStr, exprType, err := expr(ctx, node.Result)
	if err != nil {
		return nil, err
	}

	if ctx.retType != "" && exprType != ctx.retType {
		return nil, &TranspileError{
			Message: fmt.Sprintf(
				"return type %s does not match function return type %s",
				exprType,
				ctx.retType,
			),
			Node: &node,
		}
	}

	return []string{
		indentStmt(ctx.depth, retWrap(setVar("__return__", exprStr))),
	}, nil
}

func returnTupleStmt(
	ctx *transpileContext,
	node ReturnTupleStmtNode,
) ([]string, error) {
	var stmts []string
	for i, result := range node.Results {
		exprStr, _, err := expr(ctx, result)
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, indentStmt(
			ctx.depth,
			retWrap(setVar(fmt.Sprintf("__return_%d__", i), exprStr)),
		))
	}
	return stmts, nil
}

func createTaskStmt(ctx *transpileContext, node CreateTaskStmtNode) ([]string, error) {
	return nil, &TranspileError{
		Message: "create_task not yet implemented",
		Node:    &node,
	}
}

func queuePutStmt(ctx *transpileContext, node QueuePutStmtNode) ([]string, error) {
	return nil, &TranspileError{
		Message: "queue put not yet implemented",
		Node:    &node,
	}
}

func expr(ctx *transpileContext, node ExprNode) (string, string, error) {
	switch n := node.(type) {
	case *IdentNode:
		return ident(ctx, *n)
	case *BasicLitNode:
		return basicLit(*n)
	case *BinaryExprNode:
		return binaryExpr(ctx, *n)
	case *UnaryExprNode:
		return unaryExpr(ctx, *n)
	case *CallExprNode:
		return callExpr(ctx, *n)
	case *AwaitExprNode:
		return awaitExpr(ctx, *n)
	case *QueueExprNode:
		return queueExpr(ctx, *n)
	case *QueueGetNode:
		return queueGet(ctx, *n)
	case *JsonMarshalNode:
		return "", "", &TranspileError{
			Message: "json_marshal requires tuple assignment",
			Node:    node,
		}
	case *JsonUnmarshalNode:
		return "", "", &TranspileError{
			Message: "json_unmarshal requires tuple assignment",
			Node:    node,
		}
	case *ListLiteralNode:
		return listLiteral(ctx, *n)
	default:
		return "", "", &TranspileError{
			Message: fmt.Sprintf("unexpected expression type: %T", node),
			Node:    node,
		}
	}
}

func ident(ctx *transpileContext, node IdentNode) (string, string, error) {
	if node.Name == "None" {
		return "None", "none", nil
	}

	varType, exists := ctx.varTypes[node.Name]
	if !exists {
		return "", "", &TranspileError{
			Message: fmt.Sprintf("symbol %s does not exist", node.Name),
			Node:    &node,
		}
	}

	return getVar(node.Name, varType), varType, nil
}

func basicLit(node BasicLitNode) (string, string, error) {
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
		return "", "", &TranspileError{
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
		return "", "", &TranspileError{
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
			return "", "", &TranspileError{
				Message: fmt.Sprintf("operator %s requires bool operands", node.Op),
				Node:    &node,
			}
		}
		return binaryOp(xStr, node.Op, yStr), "bool", nil
	case "+", "-", "*", "/", "%":
		if xType != "int" && xType != "float" {
			return "", "", &TranspileError{
				Message: fmt.Sprintf("operator %s requires numeric operands", node.Op),
				Node:    &node,
			}
		}
		return binaryOp(xStr, node.Op, yStr), xType, nil
	default:
		return "", "", &TranspileError{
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
			return "", "", &TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator not", xType),
				Node:    &node,
			}
		}
		return unaryOp("not ", xStr), "bool", nil
	case "-":
		if xType != "int" && xType != "float" {
			return "", "", &TranspileError{
				Message: fmt.Sprintf("type %s cannot be used with operator -", xType),
				Node:    &node,
			}
		}
		return unaryOp("-", xStr), xType, nil
	default:
		return "", "", &TranspileError{
			Message: fmt.Sprintf("unexpected unary operator: %s", node.Op),
			Node:    &node,
		}
	}
}

func callExpr(ctx *transpileContext, node CallExprNode) (string, string, error) {
	return "", "", &TranspileError{
		Message: "function calls not yet implemented",
		Node:    &node,
	}
}

func awaitExpr(ctx *transpileContext, node AwaitExprNode) (string, string, error) {
	return "", "", &TranspileError{
		Message: "await expressions not yet implemented",
		Node:    &node,
	}
}

func queueExpr(ctx *transpileContext, node QueueExprNode) (string, string, error) {
	return "", "", &TranspileError{
		Message: "queue expressions not yet implemented",
		Node:    &node,
	}
}

func queueGet(ctx *transpileContext, node QueueGetNode) (string, string, error) {
	return "", "", &TranspileError{
		Message: "queue get not yet implemented",
		Node:    &node,
	}
}

func listLiteral(ctx *transpileContext, node ListLiteralNode) (string, string, error) {
	if len(node.Elems) == 0 {
		return "[]", "list[none]", nil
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
			return "", "", &TranspileError{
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

	return sliceLitPrefix(
			elemType,
		) + strings.Join(
			elemStrs,
			", ",
		) + "]", sliceType(
			elemType,
		), nil
}

func typeToString(node TypeNode) (string, error) {
	switch n := node.(type) {
	case *BasicTypeNode:
		return n.Name, nil
	case *ListTypeNode:
		elemType, err := typeToString(n.Elem)
		if err != nil {
			return "", err
		}
		return sliceType(elemType), nil
	case *QueueTypeNode:
		elemType, err := typeToString(n.Elem)
		if err != nil {
			return "", err
		}
		return "queue[" + elemType + "]", nil
	case *UserTypeNode:
		return n.Name, nil
	case *TupleTypeNode:
		var types []string
		for _, t := range n.Types {
			tStr, err := typeToString(t)
			if err != nil {
				return "", err
			}
			types = append(types, tStr)
		}
		return "tuple[" + strings.Join(types, ",") + "]", nil
	default:
		return "", &TranspileError{
			Message: fmt.Sprintf("unexpected type node: %T", node),
			Node:    node,
		}
	}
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
