package dython

import "github.com/RainingComputers/deepslate/pkg/transpilers"

func IsEqualNode(a, b transpilers.Node) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	switch n1 := a.(type) {
	case *ProgramNode:
		n2, ok := b.(*ProgramNode)
		return ok && isProgramNodeEqual(n1, n2)

	case *VarDeclNode:
		n2, ok := b.(*VarDeclNode)
		return ok && isVarDeclNodeEqual(n1, n2)

	case *FuncDeclNode:
		n2, ok := b.(*FuncDeclNode)
		return ok && isFuncDeclNodeEqual(n1, n2)

	case *BasicTypeNode:
		n2, ok := b.(*BasicTypeNode)
		return ok && isBasicTypeNodeEqual(n1, n2)

	case *ListTypeNode:
		n2, ok := b.(*ListTypeNode)
		return ok && isListTypeNodeEqual(n1, n2)

	case *DictTypeNode:
		n2, ok := b.(*DictTypeNode)
		return ok && isDictTypeNodeEqual(n1, n2)

	case *QueueTypeNode:
		n2, ok := b.(*QueueTypeNode)
		return ok && isQueueTypeNodeEqual(n1, n2)

	case *LockTypeNode:
		n2, ok := b.(*LockTypeNode)
		return ok && isLockTypeNodeEqual(n1, n2)

	case *WaitGroupTypeNode:
		_, ok := b.(*WaitGroupTypeNode)
		return ok

	case *UserTypeNode:
		n2, ok := b.(*UserTypeNode)
		return ok && isUserTypeNodeEqual(n1, n2)

	case *ResultTypeNode:
		n2, ok := b.(*ResultTypeNode)
		return ok && isResultTypeNodeEqual(n1, n2)

	case *BlockNode:
		n2, ok := b.(*BlockNode)
		return ok && isBlockNodePtrEqual(n1, n2)

	case BlockNode:
		n2, ok := b.(BlockNode)
		return ok && isBlockNodeEqual(n1, n2)

	case ParamNode:
		n2, ok := b.(ParamNode)
		return ok && isParamEqual(n1, n2)

	case CallExprNode:
		n2, ok := b.(CallExprNode)
		return ok && isCallExprNodeEqual(n1, n2)

	case CaseClauseNode:
		n2, ok := b.(CaseClauseNode)
		return ok && isCaseClauseEqual(n1, n2)

	case *ExprStmtNode:
		n2, ok := b.(*ExprStmtNode)
		return ok && isExprStmtNodeEqual(n1, n2)

	case *CreateTaskStmtNode:
		n2, ok := b.(*CreateTaskStmtNode)
		return ok && isCreateTaskStmtNodeEqual(n1, n2)

	case *QueuePutStmtNode:
		n2, ok := b.(*QueuePutStmtNode)
		return ok && isQueuePutStmtNodeEqual(n1, n2)

	case *AssignStmtNode:
		n2, ok := b.(*AssignStmtNode)
		return ok && isAssignStmtNodeEqual(n1, n2)

	case *IfStmtNode:
		n2, ok := b.(*IfStmtNode)
		return ok && isIfStmtNodeEqual(n1, n2)

	case *ForStmtNode:
		n2, ok := b.(*ForStmtNode)
		return ok && isForStmtNodeEqual(n1, n2)

	case *WhileStmtNode:
		n2, ok := b.(*WhileStmtNode)
		return ok && isWhileStmtNodeEqual(n1, n2)

	case *MatchStmtNode:
		n2, ok := b.(*MatchStmtNode)
		return ok && isMatchStmtNodeEqual(n1, n2)

	case *ReturnStmtNode:
		n2, ok := b.(*ReturnStmtNode)
		return ok && isReturnStmtNodeEqual(n1, n2)

	case *AddTaskGroupStmtNode:
		n2, ok := b.(*AddTaskGroupStmtNode)
		return ok && isAddTaskGroupStmtNodeEqual(n1, n2)

	case *WaitTaskGroupStmtNode:
		n2, ok := b.(*WaitTaskGroupStmtNode)
		return ok && isWaitTaskGroupStmtNodeEqual(n1, n2)

	case *DoneTaskGroupStmtNode:
		n2, ok := b.(*DoneTaskGroupStmtNode)
		return ok && isDoneTaskGroupStmtNodeEqual(n1, n2)

	case *LockStmtNode:
		n2, ok := b.(*LockStmtNode)
		return ok && isLockStmtNodeEqual(n1, n2)

	case *UnlockStmtNode:
		n2, ok := b.(*UnlockStmtNode)
		return ok && isUnlockStmtNodeEqual(n1, n2)

	case *SelectStmtNode:
		n2, ok := b.(*SelectStmtNode)
		return ok && isSelectStmtNodeEqual(n1, n2)

	case SelectCaseNode:
		n2, ok := b.(SelectCaseNode)
		return ok && isSelectCaseNodeEqual(n1, n2)

	case *QueueGetOpNode:
		n2, ok := b.(*QueueGetOpNode)
		return ok && n1.Queue == n2.Queue

	case *QueueGetAssignOpNode:
		n2, ok := b.(*QueueGetAssignOpNode)
		return ok && n1.Name == n2.Name && n1.Queue == n2.Queue

	case *IdentNode:
		n2, ok := b.(*IdentNode)
		return ok && isIdentNodeEqual(n1, n2)

	case *BasicLitNode:
		n2, ok := b.(*BasicLitNode)
		return ok && isBasicLitNodeEqual(n1, n2)

	case *BinaryExprNode:
		n2, ok := b.(*BinaryExprNode)
		return ok && isBinaryExprNodeEqual(n1, n2)

	case *UnaryExprNode:
		n2, ok := b.(*UnaryExprNode)
		return ok && isUnaryExprNodeEqual(n1, n2)

	case *CallExprNode:
		n2, ok := b.(*CallExprNode)
		return ok && isCallExprNodePtrEqual(n1, n2)

	case *AwaitCallExprNode:
		n2, ok := b.(*AwaitCallExprNode)
		return ok && isAwaitCallExprNodeEqual(n1, n2)

	case *QueueExprNode:
		n2, ok := b.(*QueueExprNode)
		return ok && isQueueExprNodeEqual(n1, n2)

	case *QueueGetNode:
		n2, ok := b.(*QueueGetNode)
		return ok && isQueueGetNodeEqual(n1, n2)

	case *LockExprNode:
		n2, ok := b.(*LockExprNode)
		return ok && isLockExprNodeEqual(n1, n2)

	case *WaitGroupExprNode:
		_, ok := b.(*WaitGroupExprNode)
		return ok

	case *IsInstanceNode:
		n2, ok := b.(*IsInstanceNode)
		return ok && isIsInstanceNodeEqual(n1, n2)

	case *ListLiteralNode:
		n2, ok := b.(*ListLiteralNode)
		return ok && isListLiteralNodeEqual(n1, n2)

	case *DictLiteralNode:
		n2, ok := b.(*DictLiteralNode)
		return ok && isDictLiteralNodeEqual(n1, n2)

	default:
		return false
	}
}

func isProgramNodeEqual(a, b *ProgramNode) bool {
	if len(a.Decls) != len(b.Decls) {
		return false
	}

	for i := range a.Decls {
		if !IsEqualNode(a.Decls[i], b.Decls[i]) {
			return false
		}
	}

	return true
}

func isVarDeclNodeEqual(a, b *VarDeclNode) bool {
	return a.Name == b.Name && IsEqualNode(a.Type, b.Type) && IsEqualNode(a.Init, b.Init)
}

func isFuncDeclNodeEqual(a, b *FuncDeclNode) bool {
	if a.Name != b.Name ||
		!IsEqualNode(a.Result, b.Result) ||
		!IsEqualNode(a.Body, b.Body) {
		return false
	}

	if len(a.Params) != len(b.Params) {
		return false
	}

	for i := range a.Params {
		if !IsEqualNode(a.Params[i], b.Params[i]) {
			return false
		}
	}

	return true
}

func isBasicTypeNodeEqual(a, b *BasicTypeNode) bool {
	return a.Name == b.Name
}

func isListTypeNodeEqual(a, b *ListTypeNode) bool {
	return IsEqualNode(a.Elem, b.Elem)
}

func isDictTypeNodeEqual(a, b *DictTypeNode) bool {
	return IsEqualNode(a.Key, b.Key) && IsEqualNode(a.Value, b.Value)
}

func isQueueTypeNodeEqual(a, b *QueueTypeNode) bool {
	return IsEqualNode(a.Elem, b.Elem)
}

func isLockTypeNodeEqual(a, b *LockTypeNode) bool {
	return true
}

func isUserTypeNodeEqual(a, b *UserTypeNode) bool {
	return a.Name == b.Name
}

func isResultTypeNodeEqual(a, b *ResultTypeNode) bool {
	return IsEqualNode(a.BaseType, b.BaseType)
}

func isBlockNodePtrEqual(a, b *BlockNode) bool {
	if len(a.Stmts) != len(b.Stmts) {
		return false
	}

	for i := range a.Stmts {
		if !IsEqualNode(a.Stmts[i], b.Stmts[i]) {
			return false
		}
	}

	return true
}

func isBlockNodeEqual(a, b BlockNode) bool {
	if len(a.Stmts) != len(b.Stmts) {
		return false
	}

	for i := range a.Stmts {
		if !IsEqualNode(a.Stmts[i], b.Stmts[i]) {
			return false
		}
	}

	return true
}

func isParamEqual(a, b ParamNode) bool {
	return a.Name == b.Name && IsEqualNode(a.Type, b.Type)
}

func isCallExprNodeEqual(a, b CallExprNode) bool {
	if a.Fun != b.Fun || len(a.Args) != len(b.Args) {
		return false
	}

	if !IsEqualNode(a.TypeParam, b.TypeParam) {
		return false
	}

	for i := range a.Args {
		if !IsEqualNode(a.Args[i], b.Args[i]) {
			return false
		}
	}

	return true
}

func isCaseClauseEqual(a, b CaseClauseNode) bool {
	if a.Default != b.Default || !IsEqualNode(a.Pattern, b.Pattern) {
		return false
	}

	if len(a.Body) != len(b.Body) {
		return false
	}

	for i := range a.Body {
		if !IsEqualNode(a.Body[i], b.Body[i]) {
			return false
		}
	}

	return true
}

func isExprStmtNodeEqual(a, b *ExprStmtNode) bool {
	return IsEqualNode(a.X, b.X)
}

func isCreateTaskStmtNodeEqual(a, b *CreateTaskStmtNode) bool {
	return IsEqualNode(a.Call, b.Call)
}

func isQueuePutStmtNodeEqual(a, b *QueuePutStmtNode) bool {
	return a.Queue == b.Queue && IsEqualNode(a.Value, b.Value)
}

func isAssignStmtNodeEqual(a, b *AssignStmtNode) bool {
	return a.Lhs == b.Lhs && IsEqualNode(a.Rhs, b.Rhs)
}

func isIfStmtNodeEqual(a, b *IfStmtNode) bool {
	if !IsEqualNode(a.Cond, b.Cond) || !IsEqualNode(a.Then, b.Then) {
		return false
	}

	if (a.Else == nil) != (b.Else == nil) {
		return false
	}

	if a.Else != nil && !IsEqualNode(a.Else, b.Else) {
		return false
	}

	return true
}

func isForStmtNodeEqual(a, b *ForStmtNode) bool {
	if a.Key != b.Key || a.Async != b.Async {
		return false
	}

	if (a.Value == nil) != (b.Value == nil) {
		return false
	}

	if a.Value != nil && *a.Value != *b.Value {
		return false
	}

	return IsEqualNode(a.Iter, b.Iter) && IsEqualNode(a.Body, b.Body)
}

func isWhileStmtNodeEqual(a, b *WhileStmtNode) bool {
	return IsEqualNode(a.Cond, b.Cond) && IsEqualNode(a.Body, b.Body)
}

func isMatchStmtNodeEqual(a, b *MatchStmtNode) bool {
	if !IsEqualNode(a.Expr, b.Expr) || len(a.Cases) != len(b.Cases) {
		return false
	}

	for i := range a.Cases {
		if !IsEqualNode(a.Cases[i], b.Cases[i]) {
			return false
		}
	}

	return true
}

func isReturnStmtNodeEqual(a, b *ReturnStmtNode) bool {
	return IsEqualNode(a.Result, b.Result)
}

func isIdentNodeEqual(a, b *IdentNode) bool {
	return a.Name == b.Name
}

func isBasicLitNodeEqual(a, b *BasicLitNode) bool {
	return a.Kind == b.Kind && a.Value == b.Value
}

func isBinaryExprNodeEqual(a, b *BinaryExprNode) bool {
	return a.Op == b.Op && IsEqualNode(a.X, b.X) && IsEqualNode(a.Y, b.Y)
}

func isUnaryExprNodeEqual(a, b *UnaryExprNode) bool {
	return a.Op == b.Op && IsEqualNode(a.X, b.X)
}

func isCallExprNodePtrEqual(a, b *CallExprNode) bool {
	if a.Fun != b.Fun || len(a.Args) != len(b.Args) {
		return false
	}

	if !IsEqualNode(a.TypeParam, b.TypeParam) {
		return false
	}

	for i := range a.Args {
		if !IsEqualNode(a.Args[i], b.Args[i]) {
			return false
		}
	}

	return true
}

func isAwaitCallExprNodeEqual(a, b *AwaitCallExprNode) bool {
	return isCallExprNodeEqual(a.X, b.X)
}

func isQueueExprNodeEqual(a, b *QueueExprNode) bool {
	return IsEqualNode(a.Type, b.Type) && IsEqualNode(a.Size, b.Size)
}

func isQueueGetNodeEqual(a, b *QueueGetNode) bool {
	return a.Queue == b.Queue
}

func isLockExprNodeEqual(a, b *LockExprNode) bool {
	return true
}

func isIsInstanceNodeEqual(a, b *IsInstanceNode) bool {
	return IsEqualNode(a.Value, b.Value) && IsEqualNode(a.Type, b.Type)
}

func isListLiteralNodeEqual(a, b *ListLiteralNode) bool {
	if len(a.Elems) != len(b.Elems) {
		return false
	}

	for i := range a.Elems {
		if !IsEqualNode(a.Elems[i], b.Elems[i]) {
			return false
		}
	}

	return true
}

func isDictLiteralNodeEqual(a, b *DictLiteralNode) bool {
	if len(a.Keys) != len(b.Keys) {
		return false
	}

	for i := range a.Keys {
		if !IsEqualNode(a.Keys[i], b.Keys[i]) {
			return false
		}
		if !IsEqualNode(a.Values[i], b.Values[i]) {
			return false
		}
	}

	return true
}

func isAddTaskGroupStmtNodeEqual(a, b *AddTaskGroupStmtNode) bool {
	return a.Group == b.Group && IsEqualNode(a.Value, b.Value)
}

func isWaitTaskGroupStmtNodeEqual(a, b *WaitTaskGroupStmtNode) bool {
	return a.Group == b.Group
}

func isDoneTaskGroupStmtNodeEqual(a, b *DoneTaskGroupStmtNode) bool {
	return a.Group == b.Group
}

func isLockStmtNodeEqual(a, b *LockStmtNode) bool {
	return a.Ident == b.Ident
}

func isUnlockStmtNodeEqual(a, b *UnlockStmtNode) bool {
	return a.Ident == b.Ident
}

func isSelectStmtNodeEqual(a, b *SelectStmtNode) bool {
	if len(a.Cases) != len(b.Cases) {
		return false
	}

	for i := range a.Cases {
		if !IsEqualNode(a.Cases[i], b.Cases[i]) {
			return false
		}
	}

	return true
}

func isSelectCaseNodeEqual(a, b SelectCaseNode) bool {
	if a.Default != b.Default {
		return false
	}

	if !IsEqualNode(a.Op, b.Op) {
		return false
	}

	if len(a.Body) != len(b.Body) {
		return false
	}

	for i := range a.Body {
		if !IsEqualNode(a.Body[i], b.Body[i]) {
			return false
		}
	}

	return true
}
