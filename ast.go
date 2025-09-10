package dupher

import "fmt"

type Node interface {
	Pos() int
}

type ProgramNode struct {
	PackageDecl *PackageDeclNode
	Imports     []ImportDeclNode
	Decls       []DeclNode
	Position    int
}

func (p *ProgramNode) Pos() int { return p.Position }

type PackageDeclNode struct {
	Name     string
	Position int
}

func (p *PackageDeclNode) Pos() int { return p.Position }

type ImportDeclNode struct {
	Specs    []string
	Position int
}

func (i *ImportDeclNode) Pos() int { return i.Position }

type DeclNode interface {
	Node
	declNode()
}

type VarDeclNode struct {
	Name     string
	Type     TypeNode
	Init     ExprNode
	Position int
}

func (v *VarDeclNode) Pos() int  { return v.Position }
func (v *VarDeclNode) declNode() {}
func (v *VarDeclNode) stmtNode() {}

type ShortVarDeclNode struct {
	Name     string
	Init     ExprNode
	Position int
}

func (s *ShortVarDeclNode) Pos() int  { return s.Position }
func (s *ShortVarDeclNode) stmtNode() {}
func (s *ShortVarDeclNode) exprNode() {}

type FuncDeclNode struct {
	Name     string
	Params   []*ParamNode
	Result   TypeNode
	Body     *BlockNode
	Position int
}

func (f *FuncDeclNode) Pos() int  { return f.Position }
func (f *FuncDeclNode) declNode() {}

type TypeNode interface {
	Node
	typeNode()
}

type BasicTypeNode struct {
	Name     string
	Position int
}

func (b *BasicTypeNode) Pos() int  { return b.Position }
func (b *BasicTypeNode) typeNode() {}

type ChanTypeNode struct {
	Elem     TypeNode
	Position int
}

func (c *ChanTypeNode) Pos() int  { return c.Position }
func (c *ChanTypeNode) typeNode() {}

type SliceTypeNode struct {
	Elem     TypeNode
	Position int
}

func (s *SliceTypeNode) Pos() int  { return s.Position }
func (s *SliceTypeNode) typeNode() {}

type UserTypeNode struct {
	Name     string
	Position int
}

func (u *UserTypeNode) Pos() int  { return u.Position }
func (u *UserTypeNode) typeNode() {}

type ParamNode struct {
	Name     string
	Type     TypeNode
	Position int
}

func (p *ParamNode) Pos() int { return p.Position }

type BlockNode struct {
	Stmts    []StmtNode
	Position int
}

func (b *BlockNode) Pos() int { return b.Position }

type StmtNode interface {
	Node
	stmtNode()
}

type ExprStmtNode struct {
	X        ExprNode
	Position int
}

func (e *ExprStmtNode) Pos() int  { return e.Position }
func (e *ExprStmtNode) stmtNode() {}

type GoStmtNode struct {
	Call     ExprNode
	Position int
}

func (g *GoStmtNode) Pos() int  { return g.Position }
func (g *GoStmtNode) stmtNode() {}

type SendStmtNode struct {
	Chan     ExprNode
	Value    ExprNode
	Position int
}

func (s *SendStmtNode) Pos() int  { return s.Position }
func (s *SendStmtNode) stmtNode() {}
func (s *SendStmtNode) exprNode() {}

type AssignStmtNode struct {
	Lhs      string
	Rhs      ExprNode
	Position int
}

func (a *AssignStmtNode) Pos() int  { return a.Position }
func (a *AssignStmtNode) stmtNode() {}

type IfStmtNode struct {
	Cond     ExprNode
	Then     *BlockNode
	Else     *BlockNode
	Position int
}

func (i *IfStmtNode) Pos() int  { return i.Position }
func (i *IfStmtNode) stmtNode() {}

type ForStmtNode struct {
	Cond     ExprNode
	Range    *RangeClauseNode
	Body     *BlockNode
	Position int
}

func (f *ForStmtNode) Pos() int  { return f.Position }
func (f *ForStmtNode) stmtNode() {}

type SwitchStmtNode struct {
	Tag      ExprNode
	Cases    []*CaseClauseNode
	Position int
}

func (s *SwitchStmtNode) Pos() int  { return s.Position }
func (s *SwitchStmtNode) stmtNode() {}

type SelectStmtNode struct {
	Cases    []*CaseClauseNode
	Position int
}

func (s *SelectStmtNode) Pos() int  { return s.Position }
func (s *SelectStmtNode) stmtNode() {}

type ReturnStmtNode struct {
	Result   ExprNode
	Position int
}

func (r *ReturnStmtNode) Pos() int  { return r.Position }
func (r *ReturnStmtNode) stmtNode() {}

type RangeClauseNode struct {
	Key      string
	Value    string
	X        ExprNode
	Position int
}

func (r *RangeClauseNode) Pos() int { return r.Position }

type CaseClauseNode struct {
	List     ExprNode
	Body     []StmtNode
	Default  bool
	Position int
}

func (c *CaseClauseNode) Pos() int { return c.Position }

type ExprNode interface {
	Node
	exprNode()
}

type IdentNode struct {
	Name     string
	Position int
}

func (i *IdentNode) Pos() int  { return i.Position }
func (i *IdentNode) exprNode() {}

type BasicLitNode struct {
	Kind     int
	Value    string
	Position int
}

const (
	INT = iota
	FLOAT
	STRING
	BOOL
)

func (b *BasicLitNode) Pos() int  { return b.Position }
func (b *BasicLitNode) exprNode() {}

type BinaryExprNode struct {
	X        ExprNode
	Op       string
	Y        ExprNode
	Position int
}

func (b *BinaryExprNode) Pos() int  { return b.Position }
func (b *BinaryExprNode) exprNode() {}

type UnaryExprNode struct {
	Op       string
	X        ExprNode
	Position int
}

func (u *UnaryExprNode) Pos() int  { return u.Position }
func (u *UnaryExprNode) exprNode() {}

type ChanRecvNode struct {
	Chan     *IdentNode
	Position int
}

func (c *ChanRecvNode) Pos() int  { return c.Position }
func (c *ChanRecvNode) exprNode() {}

type CallExprNode struct {
	Fun      string
	Args     []ExprNode
	Position int
}

func (c *CallExprNode) Pos() int  { return c.Position }
func (c *CallExprNode) exprNode() {}

type ChanExprNode struct {
	Type     TypeNode
	Size     ExprNode
	Position int
}

func (c *ChanExprNode) Pos() int  { return c.Position }
func (c *ChanExprNode) exprNode() {}

type SliceLiteralNode struct {
	Type     TypeNode
	Elems    []ExprNode
	Position int
}

func (s *SliceLiteralNode) Pos() int  { return s.Position }
func (s *SliceLiteralNode) exprNode() {}

type SelectorNode struct {
	X        ExprNode
	Field    string
	Position int
}

func (s *SelectorNode) Pos() int  { return s.Position }
func (s *SelectorNode) exprNode() {}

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
		if !ok {
			return false
		}
		if !IsEqual(n1.PackageDecl, n2.PackageDecl) {
			return false
		}
		if len(n1.Imports) != len(n2.Imports) {
			return false
		}
		for i := range n1.Imports {
			if !isImportDeclEqual(n1.Imports[i], n2.Imports[i]) {
				return false
			}
		}
		if len(n1.Decls) != len(n2.Decls) {
			return false
		}
		for i := range n1.Decls {
			if !IsEqual(n1.Decls[i], n2.Decls[i]) {
				return false
			}
		}
		return true

	case *PackageDeclNode:
		n2, ok := b.(*PackageDeclNode)
		return ok && n1.Name == n2.Name

	case *VarDeclNode:
		n2, ok := b.(*VarDeclNode)
		return ok && n1.Name == n2.Name && IsEqual(n1.Type, n2.Type) && IsEqual(n1.Init, n2.Init)

	case *ShortVarDeclNode:
		n2, ok := b.(*ShortVarDeclNode)
		return ok && n1.Name == n2.Name && IsEqual(n1.Init, n2.Init)

	case *FuncDeclNode:
		n2, ok := b.(*FuncDeclNode)
		if !ok || n1.Name != n2.Name || !IsEqual(n1.Result, n2.Result) || !IsEqual(n1.Body, n2.Body) {
			return false
		}
		if len(n1.Params) != len(n2.Params) {
			return false
		}
		for i := range n1.Params {
			if !isParamEqual(n1.Params[i], n2.Params[i]) {
				return false
			}
		}
		return true

	case *BasicTypeNode:
		n2, ok := b.(*BasicTypeNode)
		return ok && n1.Name == n2.Name

	case *ChanTypeNode:
		n2, ok := b.(*ChanTypeNode)
		return ok && IsEqual(n1.Elem, n2.Elem)

	case *SliceTypeNode:
		n2, ok := b.(*SliceTypeNode)
		return ok && IsEqual(n1.Elem, n2.Elem)

	case *UserTypeNode:
		n2, ok := b.(*UserTypeNode)
		return ok && n1.Name == n2.Name

	case *BlockNode:
		n2, ok := b.(*BlockNode)
		if !ok {
			return false
		}
		if n1 == nil && n2 == nil {
			return true
		}
		if n1 == nil || n2 == nil {
			return false
		}
		if len(n1.Stmts) != len(n2.Stmts) {
			return false
		}
		for i := range n1.Stmts {
			if !IsEqual(n1.Stmts[i], n2.Stmts[i]) {
				return false
			}
		}
		return true

	case *ExprStmtNode:
		n2, ok := b.(*ExprStmtNode)
		return ok && IsEqual(n1.X, n2.X)

	case *GoStmtNode:
		n2, ok := b.(*GoStmtNode)
		return ok && IsEqual(n1.Call, n2.Call)

	case *SendStmtNode:
		n2, ok := b.(*SendStmtNode)
		return ok && IsEqual(n1.Chan, n2.Chan) && IsEqual(n1.Value, n2.Value)

	case *AssignStmtNode:
		n2, ok := b.(*AssignStmtNode)
		return ok && n1.Lhs == n2.Lhs && IsEqual(n1.Rhs, n2.Rhs)

	case *IfStmtNode:
		n2, ok := b.(*IfStmtNode)
		return ok && IsEqual(n1.Cond, n2.Cond) && IsEqual(n1.Then, n2.Then) && IsEqual(n1.Else, n2.Else)

	case *ForStmtNode:
		n2, ok := b.(*ForStmtNode)
		return ok && IsEqual(n1.Cond, n2.Cond) && isRangeClauseEqual(n1.Range, n2.Range) && IsEqual(n1.Body, n2.Body)

	case *SwitchStmtNode:
		n2, ok := b.(*SwitchStmtNode)
		if !ok || !IsEqual(n1.Tag, n2.Tag) || len(n1.Cases) != len(n2.Cases) {
			return false
		}
		for i := range n1.Cases {
			if !isCaseClauseEqual(n1.Cases[i], n2.Cases[i]) {
				return false
			}
		}
		return true

	case *SelectStmtNode:
		n2, ok := b.(*SelectStmtNode)
		if !ok || len(n1.Cases) != len(n2.Cases) {
			return false
		}
		for i := range n1.Cases {
			if !isCaseClauseEqual(n1.Cases[i], n2.Cases[i]) {
				return false
			}
		}
		return true

	case *ReturnStmtNode:
		n2, ok := b.(*ReturnStmtNode)
		return ok && IsEqual(n1.Result, n2.Result)

	case *IdentNode:
		n2, ok := b.(*IdentNode)
		return ok && n1.Name == n2.Name

	case *BasicLitNode:
		n2, ok := b.(*BasicLitNode)
		return ok && n1.Kind == n2.Kind && n1.Value == n2.Value

	case *BinaryExprNode:
		n2, ok := b.(*BinaryExprNode)
		return ok && n1.Op == n2.Op && IsEqual(n1.X, n2.X) && IsEqual(n1.Y, n2.Y)

	case *UnaryExprNode:
		n2, ok := b.(*UnaryExprNode)
		return ok && n1.Op == n2.Op && IsEqual(n1.X, n2.X)

	case *ChanRecvNode:
		n2, ok := b.(*ChanRecvNode)
		return ok && IsEqual(n1.Chan, n2.Chan)

	case *CallExprNode:
		n2, ok := b.(*CallExprNode)
		if !ok || n1.Fun != n2.Fun || len(n1.Args) != len(n2.Args) {
			return false
		}
		for i := range n1.Args {
			if !IsEqual(n1.Args[i], n2.Args[i]) {
				return false
			}
		}
		return true

	case *ChanExprNode:
		n2, ok := b.(*ChanExprNode)
		return ok && IsEqual(n1.Type, n2.Type) && IsEqual(n1.Size, n2.Size)

	case *SliceLiteralNode:
		n2, ok := b.(*SliceLiteralNode)
		if !ok || !IsEqual(n1.Type, n2.Type) || len(n1.Elems) != len(n2.Elems) {
			return false
		}
		for i := range n1.Elems {
			if !IsEqual(n1.Elems[i], n2.Elems[i]) {
				return false
			}
		}
		return true

	case *SelectorNode:
		n2, ok := b.(*SelectorNode)
		return ok && n1.Field == n2.Field && IsEqual(n1.X, n2.X)

	default:
		return false
	}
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

func isParamEqual(a, b *ParamNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Name == b.Name && IsEqual(a.Type, b.Type)
}

func isRangeClauseEqual(a, b *RangeClauseNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.Key == b.Key && a.Value == b.Value && IsEqual(a.X, b.X)
}

func isCaseClauseEqual(a, b *CaseClauseNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Default != b.Default || !IsEqual(a.List, b.List) || len(a.Body) != len(b.Body) {
		return false
	}
	for i := range a.Body {
		if !IsEqual(a.Body[i], b.Body[i]) {
			return false
		}
	}
	return true
}

func Print(node Node) {
	printNode(node, 0)
}

func printNode(node Node, indent int) {
	prefix := ""
	for i := 0; i < indent; i++ {
		prefix += "  "
	}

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
		for _, p := range n.Params {
			printNode(p, indent+1)
		}
		if n.Result != nil {
			printNode(n.Result, indent+1)
		}
		if n.Body != nil {
			printNode(n.Body, indent+1)
		}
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
	case *BlockNode:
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
		fmt.Printf("%sSendStmt\n", prefix)
		if n.Chan != nil {
			printNode(n.Chan, indent+1)
		}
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
		for _, c := range n.Cases {
			printNode(c, indent+1)
		}
	case *SelectStmtNode:
		fmt.Printf("%sSelectStmt\n", prefix)
		for _, c := range n.Cases {
			printNode(c, indent+1)
		}
	case *ReturnStmtNode:
		fmt.Printf("%sReturnStmt\n", prefix)
		if n.Result != nil {
			printNode(n.Result, indent+1)
		}
	case *RangeClauseNode:
		fmt.Printf("%sRange: %s", prefix, n.Key)
		if n.Value != "" {
			fmt.Printf(", %s", n.Value)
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
		fmt.Printf("%sChanRecv: <-\n", prefix)
		printNode(n.Chan, indent+1)
	case *CallExprNode:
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

	case *SelectorNode:
		fmt.Printf("%sSelector: %s\n", prefix, n.Field)
		printNode(n.X, indent+1)
	}
}
