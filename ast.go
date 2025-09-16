package dupher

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
