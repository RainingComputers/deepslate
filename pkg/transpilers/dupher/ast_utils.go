package dupher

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

	case *PackageDeclNode:
		n2, ok := b.(*PackageDeclNode)
		return ok && isPackageDeclNodeEqual(n1, n2)

	case ImportDeclNode:
		n2, ok := b.(ImportDeclNode)
		return ok && isImportDeclEqual(n1, n2)

	case *VarDeclNode:
		n2, ok := b.(*VarDeclNode)
		return ok && isVarDeclNodeEqual(n1, n2)

	case *ShortVarDeclNode:
		n2, ok := b.(*ShortVarDeclNode)
		return ok && isShortVarDeclNodeEqual(n1, n2)

	case *FuncDeclNode:
		n2, ok := b.(*FuncDeclNode)
		return ok && isFuncDeclNodeEqual(n1, n2)

	case *BasicTypeNode:
		n2, ok := b.(*BasicTypeNode)
		return ok && isBasicTypeNodeEqual(n1, n2)

	case *ChanTypeNode:
		n2, ok := b.(*ChanTypeNode)
		return ok && isChanTypeNodeEqual(n1, n2)

	case *SliceTypeNode:
		n2, ok := b.(*SliceTypeNode)
		return ok && isSliceTypeNodeEqual(n1, n2)

	case *MapTypeNode:
		n2, ok := b.(*MapTypeNode)
		return ok && isMapTypeNodeEqual(n1, n2)

	case *UserTypeNode:
		n2, ok := b.(*UserTypeNode)
		return ok && isUserTypeNodeEqual(n1, n2)

	case *TupleTypeNode:
		n2, ok := b.(*TupleTypeNode)
		return ok && isTupleTypeNodeEqual(n1, n2)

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

	case SelectCaseNode:
		n2, ok := b.(SelectCaseNode)
		return ok && isSelectCaseEqual(n1, n2)

	case *ExprStmtNode:
		n2, ok := b.(*ExprStmtNode)
		return ok && isExprStmtNodeEqual(n1, n2)

	case *GoStmtNode:
		n2, ok := b.(*GoStmtNode)
		return ok && isGoStmtNodeEqual(n1, n2)

	case *SendStmtNode:
		n2, ok := b.(*SendStmtNode)
		return ok && isSendStmtNodeEqual(n1, n2)

	case *AssignStmtNode:
		n2, ok := b.(*AssignStmtNode)
		return ok && isAssignStmtNodeEqual(n1, n2)

	case *AssignTupleStmtNode:
		n2, ok := b.(*AssignTupleStmtNode)
		return ok && isAssignTupleStmtNodeEqual(n1, n2)

	case *ShortVarTupleDeclNode:
		n2, ok := b.(*ShortVarTupleDeclNode)
		return ok && isShortVarTupleDeclNodeEqual(n1, n2)

	case *IfStmtNode:
		n2, ok := b.(*IfStmtNode)
		return ok && isIfStmtNodeEqual(n1, n2)

	case *ForStmtNode:
		n2, ok := b.(*ForStmtNode)
		return ok && isForStmtNodeEqual(n1, n2)

	case *SwitchStmtNode:
		n2, ok := b.(*SwitchStmtNode)
		return ok && isSwitchStmtNodeEqual(n1, n2)

	case *SelectStmtNode:
		n2, ok := b.(*SelectStmtNode)
		return ok && isSelectStmtNodeEqual(n1, n2)

	case *ReturnStmtNode:
		n2, ok := b.(*ReturnStmtNode)
		return ok && isReturnStmtNodeEqual(n1, n2)

	case *ReturnTupleStmtNode:
		n2, ok := b.(*ReturnTupleStmtNode)
		return ok && isReturnTupleStmtNodeEqual(n1, n2)

	case *AddTaskGroupStmtNode:
		n2, ok := b.(*AddTaskGroupStmtNode)
		return ok && isAddTaskGroupStmtNodeEqual(n1, n2)

	case *DoneTaskGroupStmtNode:
		n2, ok := b.(*DoneTaskGroupStmtNode)
		return ok && isDoneTaskGroupStmtNodeEqual(n1, n2)

	case *LockStmtNode:
		n2, ok := b.(*LockStmtNode)
		return ok && isLockStmtNodeEqual(n1, n2)

	case *UnlockStmtNode:
		n2, ok := b.(*UnlockStmtNode)
		return ok && isUnlockStmtNodeEqual(n1, n2)

	case *WaitTaskGroupStmtNode:
		n2, ok := b.(*WaitTaskGroupStmtNode)
		return ok && isWaitTaskGroupStmtNodeEqual(n1, n2)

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

	case *ChanRecvNode:
		n2, ok := b.(*ChanRecvNode)
		return ok && isChanRecvNodeEqual(n1, n2)

	case *CallExprNode:
		n2, ok := b.(*CallExprNode)
		return ok && isCallExprNodePtrEqual(n1, n2)

	case *ChanExprNode:
		n2, ok := b.(*ChanExprNode)
		return ok && isChanExprNodeEqual(n1, n2)

	case *SliceLiteralNode:
		n2, ok := b.(*SliceLiteralNode)
		return ok && isSliceLiteralNodeEqual(n1, n2)

	case *MapLiteralNode:
		n2, ok := b.(*MapLiteralNode)
		return ok && isMapLiteralNodeEqual(n1, n2)

	case *RangeClauseNode:
		n2, ok := b.(*RangeClauseNode)
		return ok && isRangeClauseEqual(n1, n2)

	case *ChanRecvOpNode:
		n2, ok := b.(*ChanRecvOpNode)
		return ok && isChanRecvOpNodeEqual(n1, n2)

	case *ChanSendOpNode:
		n2, ok := b.(*ChanSendOpNode)
		return ok && isChanSendOpNodeEqual(n1, n2)

	case *ChanRecvAssignOpNode:
		n2, ok := b.(*ChanRecvAssignOpNode)
		return ok && isChanRecvAssignOpNodeEqual(n1, n2)

	default:
		return false
	}
}

func isProgramNodeEqual(a, b *ProgramNode) bool {
	if !IsEqualNode(a.PackageDecl, b.PackageDecl) {
		return false
	}

	if len(a.Imports) != len(b.Imports) {
		return false
	}

	for i := range a.Imports {
		if !IsEqualNode(a.Imports[i], b.Imports[i]) {
			return false
		}
	}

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

func isPackageDeclNodeEqual(a, b *PackageDeclNode) bool {
	return a.Name == b.Name
}

func isVarDeclNodeEqual(a, b *VarDeclNode) bool {
	return a.Name == b.Name && IsEqualNode(a.Type, b.Type) && IsEqualNode(a.Init, b.Init)
}

func isShortVarDeclNodeEqual(a, b *ShortVarDeclNode) bool {
	return a.Name == b.Name && IsEqualNode(a.Init, b.Init)
}

func isFuncDeclNodeEqual(a, b *FuncDeclNode) bool {
	if a.Name != b.Name || !IsEqualNode(a.Result, b.Result) ||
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

func isChanTypeNodeEqual(a, b *ChanTypeNode) bool {
	return IsEqualNode(a.Elem, b.Elem)
}

func isSliceTypeNodeEqual(a, b *SliceTypeNode) bool {
	return IsEqualNode(a.Elem, b.Elem)
}

func isMapTypeNodeEqual(a, b *MapTypeNode) bool {
	return IsEqualNode(a.Key, b.Key) && IsEqualNode(a.Value, b.Value)
}

func isUserTypeNodeEqual(a, b *UserTypeNode) bool {
	return a.Name == b.Name
}

func isTupleTypeNodeEqual(a, b *TupleTypeNode) bool {
	if len(a.Types) != len(b.Types) {
		return false
	}

	for i := range a.Types {
		if !IsEqualNode(a.Types[i], b.Types[i]) {
			return false
		}
	}

	return true
}

func isBlockNodePtrEqual(a, b *BlockNode) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	return isStmtsEqual(a.Stmts, b.Stmts)
}

func isBlockNodeEqual(a, b BlockNode) bool {
	return isStmtsEqual(a.Stmts, b.Stmts)
}

func isStmtsEqual(a, b []StmtNode) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if !IsEqualNode(a[i], b[i]) {
			return false
		}
	}

	return true
}

func isParamEqual(a, b ParamNode) bool {
	return a.Name == b.Name && IsEqualNode(a.Type, b.Type)
}

func isCallExprNodeEqual(a, b CallExprNode) bool {
	if a.Fun != b.Fun || a.Package != b.Package ||
		len(a.Args) != len(b.Args) {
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
	return a.Default == b.Default && IsEqualNode(a.X, b.X) && isStmtsEqual(a.Body, b.Body)
}

func isSelectCaseEqual(a, b SelectCaseNode) bool {
	return a.Default == b.Default && IsEqualNode(a.Op, b.Op) &&
		isStmtsEqual(a.Body, b.Body)
}

func isExprStmtNodeEqual(a, b *ExprStmtNode) bool {
	return IsEqualNode(a.X, b.X)
}

func isGoStmtNodeEqual(a, b *GoStmtNode) bool {
	return IsEqualNode(a.Call, b.Call)
}

func isSendStmtNodeEqual(a, b *SendStmtNode) bool {
	return a.Chan == b.Chan && IsEqualNode(a.Value, b.Value)
}

func isAssignStmtNodeEqual(a, b *AssignStmtNode) bool {
	return a.Lhs == b.Lhs && IsEqualNode(a.Rhs, b.Rhs)
}

func isAssignTupleStmtNodeEqual(a, b *AssignTupleStmtNode) bool {
	if len(a.Lhs) != len(b.Lhs) {
		return false
	}

	for i := range a.Lhs {
		if a.Lhs[i] != b.Lhs[i] {
			return false
		}
	}

	return IsEqualNode(a.Rhs, b.Rhs)
}

func isShortVarTupleDeclNodeEqual(a, b *ShortVarTupleDeclNode) bool {
	if len(a.Names) != len(b.Names) {
		return false
	}

	for i := range a.Names {
		if a.Names[i] != b.Names[i] {
			return false
		}
	}

	return IsEqualNode(a.Init, b.Init)
}

func isIfStmtNodeEqual(a, b *IfStmtNode) bool {
	return IsEqualNode(a.Cond, b.Cond) && IsEqualNode(a.Then, b.Then) &&
		IsEqualNode(a.Else, b.Else)
}

func isForStmtNodeEqual(a, b *ForStmtNode) bool {
	return IsEqualNode(a.Cond, b.Cond) && IsEqualNode(a.Range, b.Range) &&
		IsEqualNode(a.Body, b.Body)
}

func isSwitchStmtNodeEqual(a, b *SwitchStmtNode) bool {
	if !IsEqualNode(a.Tag, b.Tag) || len(a.Cases) != len(b.Cases) {
		return false
	}

	for i := range a.Cases {
		if !IsEqualNode(a.Cases[i], b.Cases[i]) {
			return false
		}
	}

	return true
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

func isReturnStmtNodeEqual(a, b *ReturnStmtNode) bool {
	return IsEqualNode(a.Result, b.Result)
}

func isReturnTupleStmtNodeEqual(a, b *ReturnTupleStmtNode) bool {
	if len(a.Results) != len(b.Results) {
		return false
	}

	for i := range a.Results {
		if !IsEqualNode(a.Results[i], b.Results[i]) {
			return false
		}
	}

	return true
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

func isChanRecvNodeEqual(a, b *ChanRecvNode) bool {
	return a.Chan == b.Chan
}

func isCallExprNodePtrEqual(a, b *CallExprNode) bool {
	if a.Fun != b.Fun || a.Package != b.Package ||
		len(a.Args) != len(b.Args) {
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

func isChanExprNodeEqual(a, b *ChanExprNode) bool {
	return IsEqualNode(a.Type, b.Type) && IsEqualNode(a.Size, b.Size)
}

func isSliceLiteralNodeEqual(a, b *SliceLiteralNode) bool {
	if !IsEqualNode(a.Type, b.Type) || len(a.Elems) != len(b.Elems) {
		return false
	}

	for i := range a.Elems {
		if !IsEqualNode(a.Elems[i], b.Elems[i]) {
			return false
		}
	}

	return true
}

func isMapLiteralNodeEqual(a, b *MapLiteralNode) bool {
	if !IsEqualNode(a.KeyType, b.KeyType) || !IsEqualNode(a.ValueType, b.ValueType) {
		return false
	}

	if len(a.Keys) != len(b.Keys) || len(a.Values) != len(b.Values) {
		return false
	}

	for i := range a.Keys {
		if !IsEqualNode(a.Keys[i], b.Keys[i]) {
			return false
		}
	}

	for i := range a.Values {
		if !IsEqualNode(a.Values[i], b.Values[i]) {
			return false
		}
	}

	return true
}

func isChanRecvOpNodeEqual(a, b *ChanRecvOpNode) bool {
	return a.Chan == b.Chan
}

func isChanSendOpNodeEqual(a, b *ChanSendOpNode) bool {
	return a.Chan == b.Chan && IsEqualNode(a.Value, b.Value)
}

func isChanRecvAssignOpNodeEqual(a, b *ChanRecvAssignOpNode) bool {
	return a.Name == b.Name && a.Chan == b.Chan
}

func isImportDeclEqual(a, b ImportDeclNode) bool {
	if len(a.Specs) != len(b.Specs) {
		return false
	}

	for i := range a.Specs {
		if !isImportSpecEqual(a.Specs[i], b.Specs[i]) {
			return false
		}
	}

	return true
}

func isImportSpecEqual(a, b ImportSpecNode) bool {
	return a.Path == b.Path
}

func isRangeClauseEqual(a, b *RangeClauseNode) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	if (a.Value == nil) != (b.Value == nil) {
		return false
	}
	if a.Value != nil && *a.Value != *b.Value {
		return false
	}

	return a.Key == b.Key && IsEqualNode(a.X, b.X)
}

func isAddTaskGroupStmtNodeEqual(a, b *AddTaskGroupStmtNode) bool {
	return a.Group == b.Group && IsEqualNode(a.Task, b.Task)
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

func isWaitTaskGroupStmtNodeEqual(a, b *WaitTaskGroupStmtNode) bool {
	return a.Group == b.Group
}
