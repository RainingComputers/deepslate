package dupher

import "github.com/RainingComputers/deepslate/pkg/transpilers"

type ProgramNode struct {
	PackageDecl *PackageDeclNode
	Imports     []ImportDeclNode
	Decls       []DeclNode
	Position    int
	Line        int
	Col         int
}

func (p ProgramNode) Loc() (int, int, int) {
	return p.Position, p.Line, p.Col
}

type PackageDeclNode struct {
	Name     string
	Position int
	Line     int
	Col      int
}

func (p PackageDeclNode) Loc() (int, int, int) {
	return p.Position, p.Line, p.Col
}

type ImportSpecNode struct {
	Path     string
	Position int
	Line     int
	Col      int
}

func (i ImportSpecNode) Loc() (int, int, int) {
	return i.Position, i.Line, i.Col
}

type ImportDeclNode struct {
	Specs    []ImportSpecNode
	Position int
	Line     int
	Col      int
}

func (i ImportDeclNode) Loc() (int, int, int) {
	return i.Position, i.Line, i.Col
}

type DeclNode interface {
	transpilers.Node
	declNode()
}

type FuncDeclNode struct {
	Name     string
	Params   []ParamNode
	Result   TypeNode
	Body     BlockNode
	Position int
	Line     int
	Col      int
}

func (f FuncDeclNode) Loc() (int, int, int) {
	return f.Position, f.Line, f.Col
}
func (f FuncDeclNode) declNode() {}

type TypeNode interface {
	transpilers.Node
	typeNode()
}

type BasicTypeNode struct {
	Name     string
	Position int
	Line     int
	Col      int
}

func (b BasicTypeNode) Loc() (int, int, int) {
	return b.Position, b.Line, b.Col
}
func (b BasicTypeNode) typeNode() {}

type ChanTypeNode struct {
	Elem     TypeNode
	Position int
	Line     int
	Col      int
}

func (c ChanTypeNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanTypeNode) typeNode() {}

type SliceTypeNode struct {
	Elem     TypeNode
	Position int
	Line     int
	Col      int
}

func (s SliceTypeNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s SliceTypeNode) typeNode() {}

type MapTypeNode struct {
	Key      TypeNode
	Value    TypeNode
	Position int
	Line     int
	Col      int
}

func (m MapTypeNode) Loc() (int, int, int) {
	return m.Position, m.Line, m.Col
}
func (m MapTypeNode) typeNode() {}

type UserTypeNode struct {
	Name     string
	Position int
	Line     int
	Col      int
}

func (u UserTypeNode) Loc() (int, int, int) {
	return u.Position, u.Line, u.Col
}
func (u UserTypeNode) typeNode() {}

type TupleTypeNode struct {
	Types    []TypeNode
	Position int
	Line     int
	Col      int
}

func (t TupleTypeNode) Loc() (int, int, int) {
	return t.Position, t.Line, t.Col
}
func (t TupleTypeNode) typeNode() {}

type ParamNode struct {
	Name     string
	Type     TypeNode
	Position int
	Line     int
	Col      int
}

func (p ParamNode) Loc() (int, int, int) {
	return p.Position, p.Line, p.Col
}

type BlockNode struct {
	Stmts    []StmtNode
	Position int
	Line     int
	Col      int
}

func (b BlockNode) Loc() (int, int, int) {
	return b.Position, b.Line, b.Col
}

type StmtNode interface {
	transpilers.Node
	stmtNode()
}

type VarDeclNode struct {
	Name     string
	Type     TypeNode
	Init     ExprNode
	Position int
	Line     int
	Col      int
}

func (v VarDeclNode) Loc() (int, int, int) {
	return v.Position, v.Line, v.Col
}
func (v VarDeclNode) stmtNode() {}

type ShortVarDeclNode struct {
	Name     string
	Init     ExprNode
	Position int
	Line     int
	Col      int
}

func (s ShortVarDeclNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s ShortVarDeclNode) stmtNode() {}

type ShortVarTupleDeclNode struct {
	Names    []string
	Init     ExprNode
	Position int
	Line     int
	Col      int
}

func (s ShortVarTupleDeclNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s ShortVarTupleDeclNode) stmtNode() {}

type ExprStmtNode struct {
	X        ExprNode
	Position int
	Line     int
	Col      int
}

func (e ExprStmtNode) Loc() (int, int, int) {
	return e.Position, e.Line, e.Col
}
func (e ExprStmtNode) stmtNode() {}

type GoStmtNode struct {
	Call     CallExprNode
	Position int
	Line     int
	Col      int
}

func (g GoStmtNode) Loc() (int, int, int) {
	return g.Position, g.Line, g.Col
}
func (g GoStmtNode) stmtNode() {}

type SendStmtNode struct {
	Chan     string
	Value    ExprNode
	Position int
	Line     int
	Col      int
}

func (s SendStmtNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s SendStmtNode) stmtNode() {}

type AssignStmtNode struct {
	Lhs      string
	Rhs      ExprNode
	Position int
	Line     int
	Col      int
}

func (a AssignStmtNode) Loc() (int, int, int) {
	return a.Position, a.Line, a.Col
}
func (a AssignStmtNode) stmtNode() {}

type AssignTupleStmtNode struct {
	Lhs      []string
	Rhs      ExprNode
	Position int
	Line     int
	Col      int
}

func (a AssignTupleStmtNode) Loc() (int, int, int) {
	return a.Position, a.Line, a.Col
}
func (a AssignTupleStmtNode) stmtNode() {}

type IfStmtNode struct {
	Cond     ExprNode
	Then     BlockNode
	Else     *BlockNode
	Position int
	Line     int
	Col      int
}

func (i IfStmtNode) Loc() (int, int, int) {
	return i.Position, i.Line, i.Col
}
func (i IfStmtNode) stmtNode() {}

type ForStmtNode struct {
	Cond     ExprNode
	Range    *RangeClauseNode
	Body     BlockNode
	Position int
	Line     int
	Col      int
}

func (f ForStmtNode) Loc() (int, int, int) {
	return f.Position, f.Line, f.Col
}
func (f ForStmtNode) stmtNode() {}

type SwitchStmtNode struct {
	Tag      ExprNode
	Cases    []CaseClauseNode
	Position int
	Line     int
	Col      int
}

func (s SwitchStmtNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s SwitchStmtNode) stmtNode() {}

type SelectStmtNode struct {
	Cases    []SelectCaseNode
	Position int
	Line     int
	Col      int
}

func (s SelectStmtNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s SelectStmtNode) stmtNode() {}

type ReturnStmtNode struct {
	Result   ExprNode
	Position int
	Line     int
	Col      int
}

func (r ReturnStmtNode) Loc() (int, int, int) {
	return r.Position, r.Line, r.Col
}
func (r ReturnStmtNode) stmtNode() {}

type ReturnTupleStmtNode struct {
	Results  []ExprNode
	Position int
	Line     int
	Col      int
}

func (r ReturnTupleStmtNode) Loc() (int, int, int) {
	return r.Position, r.Line, r.Col
}
func (r ReturnTupleStmtNode) stmtNode() {}

type AddTaskGroupStmtNode struct {
	Group    string
	Task     ExprNode
	Position int
	Line     int
	Col      int
}

func (a AddTaskGroupStmtNode) Loc() (int, int, int) {
	return a.Position, a.Line, a.Col
}
func (a AddTaskGroupStmtNode) stmtNode() {}

type DoneTaskGroupStmtNode struct {
	Group    string
	Position int
	Line     int
	Col      int
}

func (d DoneTaskGroupStmtNode) Loc() (int, int, int) {
	return d.Position, d.Line, d.Col
}
func (d DoneTaskGroupStmtNode) stmtNode() {}

type LockStmtNode struct {
	Ident    string
	Position int
	Line     int
	Col      int
}

func (l LockStmtNode) Loc() (int, int, int) {
	return l.Position, l.Line, l.Col
}
func (l LockStmtNode) stmtNode() {}

type UnlockStmtNode struct {
	Ident    string
	Position int
	Line     int
	Col      int
}

func (u UnlockStmtNode) Loc() (int, int, int) {
	return u.Position, u.Line, u.Col
}
func (u UnlockStmtNode) stmtNode() {}

type WaitTaskGroupStmtNode struct {
	Group    string
	Position int
	Line     int
	Col      int
}

func (w WaitTaskGroupStmtNode) Loc() (int, int, int) {
	return w.Position, w.Line, w.Col
}
func (w WaitTaskGroupStmtNode) stmtNode() {}

type RangeClauseNode struct {
	Key      string
	Value    *string
	X        ExprNode
	Position int
	Line     int
	Col      int
}

func (r RangeClauseNode) Loc() (int, int, int) {
	return r.Position, r.Line, r.Col
}

type CaseClauseNode struct {
	X        ExprNode
	Body     []StmtNode
	Default  bool
	Position int
	Line     int
	Col      int
}

func (c CaseClauseNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}

type SelectCaseNode struct {
	Op       ChanOpNode
	Body     []StmtNode
	Default  bool
	Position int
	Line     int
	Col      int
}

func (s SelectCaseNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}

type ChanOpNode interface {
	transpilers.Node
	chanOpNode()
}

type ChanRecvOpNode struct {
	Chan     string
	Position int
	Line     int
	Col      int
}

func (c ChanRecvOpNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanRecvOpNode) chanOpNode() {}

type ChanSendOpNode struct {
	Chan     string
	Value    ExprNode
	Position int
	Line     int
	Col      int
}

func (c ChanSendOpNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanSendOpNode) chanOpNode() {}

type ChanRecvAssignOpNode struct {
	Name     string
	Chan     string
	Position int
	Line     int
	Col      int
}

func (c ChanRecvAssignOpNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanRecvAssignOpNode) chanOpNode() {}

type ExprNode interface {
	transpilers.Node
	exprNode()
}

type IdentNode struct {
	Name     string
	Position int
	Line     int
	Col      int
}

func (i IdentNode) Loc() (int, int, int) {
	return i.Position, i.Line, i.Col
}
func (i IdentNode) exprNode() {}

type BasicLitNode struct {
	Kind     int
	Value    string
	Position int
	Line     int
	Col      int
}

const (
	LIT_INT = iota
	LIT_FLOAT
	LIT_STRING
	LIT_BOOL
	LIT_DURATION
)

func (b BasicLitNode) Loc() (int, int, int) {
	return b.Position, b.Line, b.Col
}
func (b BasicLitNode) exprNode() {}

type BinaryExprNode struct {
	X        ExprNode
	Op       string
	Y        ExprNode
	Position int
	Line     int
	Col      int
}

func (b BinaryExprNode) Loc() (int, int, int) {
	return b.Position, b.Line, b.Col
}
func (b BinaryExprNode) exprNode() {}

type UnaryExprNode struct {
	Op       string
	X        ExprNode
	Position int
	Line     int
	Col      int
}

func (u UnaryExprNode) Loc() (int, int, int) {
	return u.Position, u.Line, u.Col
}
func (u UnaryExprNode) exprNode() {}

type ChanRecvNode struct {
	Chan     string
	Position int
	Line     int
	Col      int
}

func (c ChanRecvNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanRecvNode) exprNode() {}

type CallExprNode struct {
	Package   string
	Fun       string
	Args      []ExprNode
	TypeParam TypeNode
	Position  int
	Line      int
	Col       int
}

func (c CallExprNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c CallExprNode) exprNode() {}

type ChanExprNode struct {
	Type     TypeNode
	Size     ExprNode
	Position int
	Line     int
	Col      int
}

func (c ChanExprNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c ChanExprNode) exprNode() {}

type SliceLiteralNode struct {
	Type     TypeNode
	Elems    []ExprNode
	Position int
	Line     int
	Col      int
}

func (s SliceLiteralNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}
func (s SliceLiteralNode) exprNode() {}

type MapLiteralNode struct {
	KeyType   TypeNode
	ValueType TypeNode
	Keys      []ExprNode
	Values    []ExprNode
	Position  int
	Line      int
	Col       int
}

func (m MapLiteralNode) Loc() (int, int, int) {
	return m.Position, m.Line, m.Col
}
func (m MapLiteralNode) exprNode() {}
