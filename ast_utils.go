package dupher

import (
	"fmt"
	"strings"
)

func IsEqual(a, b Node) bool {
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

	case *UserTypeNode:
		n2, ok := b.(*UserTypeNode)
		return ok && isUserTypeNodeEqual(n1, n2)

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
	if !IsEqual(a.PackageDecl, b.PackageDecl) {
		return false
	}

	if len(a.Imports) != len(b.Imports) {
		return false
	}

	for i := range a.Imports {
		if !IsEqual(a.Imports[i], b.Imports[i]) {
			return false
		}
	}

	if len(a.Decls) != len(b.Decls) {
		return false
	}

	for i := range a.Decls {
		if !IsEqual(a.Decls[i], b.Decls[i]) {
			return false
		}
	}

	return true
}

func isPackageDeclNodeEqual(a, b *PackageDeclNode) bool {
	return a.Name == b.Name
}

func isVarDeclNodeEqual(a, b *VarDeclNode) bool {
	return a.Name == b.Name && IsEqual(a.Type, b.Type) && IsEqual(a.Init, b.Init)
}

func isShortVarDeclNodeEqual(a, b *ShortVarDeclNode) bool {
	return a.Name == b.Name && IsEqual(a.Init, b.Init)
}

func isFuncDeclNodeEqual(a, b *FuncDeclNode) bool {
	if a.Name != b.Name || !IsEqual(a.Result, b.Result) || !IsEqual(a.Body, b.Body) {
		return false
	}

	if len(a.Params) != len(b.Params) {
		return false
	}

	for i := range a.Params {
		if !IsEqual(a.Params[i], b.Params[i]) {
			return false
		}
	}

	return true
}

func isBasicTypeNodeEqual(a, b *BasicTypeNode) bool {
	return a.Name == b.Name
}

func isChanTypeNodeEqual(a, b *ChanTypeNode) bool {
	return IsEqual(a.Elem, b.Elem)
}

func isSliceTypeNodeEqual(a, b *SliceTypeNode) bool {
	return IsEqual(a.Elem, b.Elem)
}

func isUserTypeNodeEqual(a, b *UserTypeNode) bool {
	return a.Name == b.Name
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
		if !IsEqual(a[i], b[i]) {
			return false
		}
	}

	return true
}

func isParamEqual(a, b ParamNode) bool {
	return a.Name == b.Name && IsEqual(a.Type, b.Type)
}

func isCallExprNodeEqual(a, b CallExprNode) bool {
	if a.Fun != b.Fun || len(a.Args) != len(b.Args) {
		return false
	}

	for i := range a.Args {
		if !IsEqual(a.Args[i], b.Args[i]) {
			return false
		}
	}

	return true
}

func isCaseClauseEqual(a, b CaseClauseNode) bool {
	return a.Default == b.Default && IsEqual(a.List, b.List) && isStmtsEqual(a.Body, b.Body)
}

func isSelectCaseEqual(a, b SelectCaseNode) bool {
	return a.Default == b.Default && IsEqual(a.Op, b.Op) && isStmtsEqual(a.Body, b.Body)
}

func isExprStmtNodeEqual(a, b *ExprStmtNode) bool {
	return IsEqual(a.X, b.X)
}

func isGoStmtNodeEqual(a, b *GoStmtNode) bool {
	return IsEqual(a.Call, b.Call)
}

func isSendStmtNodeEqual(a, b *SendStmtNode) bool {
	return a.Chan == b.Chan && IsEqual(a.Value, b.Value)
}

func isAssignStmtNodeEqual(a, b *AssignStmtNode) bool {
	return a.Lhs == b.Lhs && IsEqual(a.Rhs, b.Rhs)
}

func isIfStmtNodeEqual(a, b *IfStmtNode) bool {
	return IsEqual(a.Cond, b.Cond) && IsEqual(a.Then, b.Then) && IsEqual(a.Else, b.Else)
}

func isForStmtNodeEqual(a, b *ForStmtNode) bool {
	return IsEqual(a.Cond, b.Cond) && IsEqual(a.Range, b.Range) && IsEqual(a.Body, b.Body)
}

func isSwitchStmtNodeEqual(a, b *SwitchStmtNode) bool {
	if !IsEqual(a.Tag, b.Tag) || len(a.Cases) != len(b.Cases) {
		return false
	}

	for i := range a.Cases {
		if !IsEqual(a.Cases[i], b.Cases[i]) {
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
		if !IsEqual(a.Cases[i], b.Cases[i]) {
			return false
		}
	}

	return true
}

func isReturnStmtNodeEqual(a, b *ReturnStmtNode) bool {
	return IsEqual(a.Result, b.Result)
}

func isIdentNodeEqual(a, b *IdentNode) bool {
	return a.Name == b.Name
}

func isBasicLitNodeEqual(a, b *BasicLitNode) bool {
	return a.Kind == b.Kind && a.Value == b.Value
}

func isBinaryExprNodeEqual(a, b *BinaryExprNode) bool {
	return a.Op == b.Op && IsEqual(a.X, b.X) && IsEqual(a.Y, b.Y)
}

func isUnaryExprNodeEqual(a, b *UnaryExprNode) bool {
	return a.Op == b.Op && IsEqual(a.X, b.X)
}

func isChanRecvNodeEqual(a, b *ChanRecvNode) bool {
	return a.Chan == b.Chan
}

func isCallExprNodePtrEqual(a, b *CallExprNode) bool {
	if a.Fun != b.Fun || len(a.Args) != len(b.Args) {
		return false
	}

	for i := range a.Args {
		if !IsEqual(a.Args[i], b.Args[i]) {
			return false
		}
	}

	return true
}

func isChanExprNodeEqual(a, b *ChanExprNode) bool {
	return IsEqual(a.Type, b.Type) && IsEqual(a.Size, b.Size)
}

func isSliceLiteralNodeEqual(a, b *SliceLiteralNode) bool {
	if !IsEqual(a.Type, b.Type) || len(a.Elems) != len(b.Elems) {
		return false
	}

	for i := range a.Elems {
		if !IsEqual(a.Elems[i], b.Elems[i]) {
			return false
		}
	}

	return true
}

func isChanRecvOpNodeEqual(a, b *ChanRecvOpNode) bool {
	return a.Chan == b.Chan
}

func isChanSendOpNodeEqual(a, b *ChanSendOpNode) bool {
	return a.Chan == b.Chan && IsEqual(a.Value, b.Value)
}

func isChanRecvAssignOpNodeEqual(a, b *ChanRecvAssignOpNode) bool {
	return a.Name == b.Name && a.Chan == b.Chan
}

func isImportDeclEqual(a, b ImportDeclNode) bool {
	if len(a.Specs) != len(b.Specs) {
		return false
	}

	for i := range a.Specs {
		if a.Specs[i] != b.Specs[i] {
			return false
		}
	}

	return true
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

	return a.Key == b.Key && IsEqual(a.X, b.X)
}

func Print(node Node) {
	printNode(node, 0)
}

func printNode(node Node, indent int) {
	prefix := strings.Repeat("  ", indent)

	switch n := node.(type) {
	case *ProgramNode:
		fmt.Printf("%sProgram\n", prefix)
		if n.PackageDecl != nil {
			printNode(n.PackageDecl, indent+1)
		}
		for _, imp := range n.Imports {
			printNode(&imp, indent+1)
		}
		for _, decl := range n.Decls {
			printNode(decl, indent+1)
		}

	case *PackageDeclNode:
		fmt.Printf("%sPackage: %s\n", prefix, n.Name)

	case *ImportDeclNode:
		fmt.Printf("%sImport: %v\n", prefix, n.Specs)

	case *VarDeclNode:
		fmt.Printf("%sVarDecl: %s\n", prefix, n.Name)
		if n.Type != nil {
			printNode(n.Type, indent+1)
		}
		if n.Init != nil {
			printNode(n.Init, indent+1)
		}

	case *ShortVarDeclNode:
		fmt.Printf("%sShortVarDecl: %s :=\n", prefix, n.Name)
		printNode(n.Init, indent+1)

	case *FuncDeclNode:
		fmt.Printf("%sFunc: %s\n", prefix, n.Name)
		for i := range n.Params {
			printNode(n.Params[i], indent+1)
		}
		if n.Result != nil {
			printNode(n.Result, indent+1)
		}

		printNode(n.Body, indent+1)

	case *BasicTypeNode:
		fmt.Printf("%sType: %s\n", prefix, n.Name)

	case *ChanTypeNode:
		fmt.Printf("%sChanType\n", prefix)
		printNode(n.Elem, indent+1)

	case *SliceTypeNode:
		fmt.Printf("%sSliceType\n", prefix)
		printNode(n.Elem, indent+1)

	case *ParamNode:
		fmt.Printf("%sParam: %s\n", prefix, n.Name)
		printNode(n.Type, indent+1)

	case ParamNode:
		fmt.Printf("%sParam: %s\n", prefix, n.Name)
		printNode(n.Type, indent+1)

	case *BlockNode:
		fmt.Printf("%sBlock\n", prefix)
		for _, stmt := range n.Stmts {
			printNode(stmt, indent+1)
		}

	case BlockNode:
		fmt.Printf("%sBlock\n", prefix)
		for _, stmt := range n.Stmts {
			printNode(stmt, indent+1)
		}

	case *ExprStmtNode:
		fmt.Printf("%sExprStmt\n", prefix)
		printNode(n.X, indent+1)

	case *GoStmtNode:
		fmt.Printf("%sGoStmt\n", prefix)
		printNode(n.Call, indent+1)

	case *SendStmtNode:
		fmt.Printf("%sSendStmt: %s <-\n", prefix, n.Chan)
		printNode(n.Value, indent+1)

	case *AssignStmtNode:
		fmt.Printf("%sAssign: %s =\n", prefix, n.Lhs)
		printNode(n.Rhs, indent+1)

	case *IfStmtNode:
		fmt.Printf("%sIfStmt\n", prefix)
		printNode(n.Cond, indent+1)
		printNode(n.Then, indent+1)
		if n.Else != nil {
			printNode(n.Else, indent+1)
		}

	case *ForStmtNode:
		fmt.Printf("%sForStmt\n", prefix)
		if n.Cond != nil {
			printNode(n.Cond, indent+1)
		}
		if n.Range != nil {
			printNode(n.Range, indent+1)
		}
		printNode(n.Body, indent+1)

	case *SwitchStmtNode:
		fmt.Printf("%sSwitchStmt\n", prefix)
		if n.Tag != nil {
			printNode(n.Tag, indent+1)
		}
		for i := range n.Cases {
			printNode(n.Cases[i], indent+1)
		}

	case *SelectStmtNode:
		fmt.Printf("%sSelectStmt\n", prefix)
		for i := range n.Cases {
			printNode(n.Cases[i], indent+1)
		}

	case *ReturnStmtNode:
		fmt.Printf("%sReturnStmt\n", prefix)
		if n.Result != nil {
			printNode(n.Result, indent+1)
		}

	case *RangeClauseNode:
		fmt.Printf("%sRange: %s", prefix, n.Key)
		if n.Value != nil {
			fmt.Printf(", %s", *n.Value)
		}
		fmt.Printf(" :=\n")
		printNode(n.X, indent+1)

	case *CaseClauseNode:
		if n.Default {
			fmt.Printf("%sDefault:\n", prefix)
		} else {
			fmt.Printf("%sCase:\n", prefix)
			printNode(n.List, indent+1)
		}
		for _, stmt := range n.Body {
			printNode(stmt, indent+1)
		}

	case CaseClauseNode:
		if n.Default {
			fmt.Printf("%sDefault:\n", prefix)
		} else {
			fmt.Printf("%sCase:\n", prefix)
			printNode(n.List, indent+1)
		}
		for _, stmt := range n.Body {
			printNode(stmt, indent+1)
		}

	case *IdentNode:
		fmt.Printf("%sIdent: %s\n", prefix, n.Name)

	case *BasicLitNode:
		fmt.Printf("%sLiteral: %s\n", prefix, n.Value)

	case *BinaryExprNode:
		fmt.Printf("%sBinaryExpr: %s\n", prefix, n.Op)
		printNode(n.X, indent+1)
		printNode(n.Y, indent+1)

	case *UnaryExprNode:
		fmt.Printf("%sUnaryExpr: %s\n", prefix, n.Op)
		printNode(n.X, indent+1)

	case *ChanRecvNode:
		fmt.Printf("%sChanRecv: <- %s\n", prefix, n.Chan)

	case *CallExprNode:
		fmt.Printf("%sCall: %s\n", prefix, n.Fun)
		for _, arg := range n.Args {
			printNode(arg, indent+1)
		}

	case CallExprNode:
		fmt.Printf("%sCall: %s\n", prefix, n.Fun)
		for _, arg := range n.Args {
			printNode(arg, indent+1)
		}

	case *ChanExprNode:
		fmt.Printf("%sChanExpr\n", prefix)
		printNode(n.Type, indent+1)
		if n.Size != nil {
			printNode(n.Size, indent+1)
		}

	case *SliceLiteralNode:
		fmt.Printf("%sSliceLiteral\n", prefix)
		printNode(n.Type, indent+1)
		for _, elem := range n.Elems {
			printNode(elem, indent+1)
		}

	}
}
