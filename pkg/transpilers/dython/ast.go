package dython

import "github.com/RainingComputers/deepslate/pkg/transpilers"

type ProgramNode struct {
	Decls    []DeclNode
	Position int
	Line     int
	Col      int
}

func (p ProgramNode) Loc() (int, int, int) {
	return p.Position, p.Line, p.Col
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

type ListTypeNode struct {
	Elem     TypeNode
	Position int
	Line     int
	Col      int
}

func (l ListTypeNode) Loc() (int, int, int) {
	return l.Position, l.Line, l.Col
}
func (l ListTypeNode) typeNode() {}

type DictTypeNode struct {
	Key      TypeNode
	Value    TypeNode
	Position int
	Line     int
	Col      int
}

func (d DictTypeNode) Loc() (int, int, int) {
	return d.Position, d.Line, d.Col
}
func (d DictTypeNode) typeNode() {}

type QueueTypeNode struct {
	Elem     TypeNode
	Position int
	Line     int
	Col      int
}

func (q QueueTypeNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueueTypeNode) typeNode() {}

type LockTypeNode struct {
	Position int
	Line     int
	Col      int
}

func (l LockTypeNode) Loc() (int, int, int) {
	return l.Position, l.Line, l.Col
}
func (l LockTypeNode) typeNode() {}

type WaitGroupTypeNode struct {
	Position int
	Line     int
	Col      int
}

func (t WaitGroupTypeNode) Loc() (int, int, int) {
	return t.Position, t.Line, t.Col
}
func (t WaitGroupTypeNode) typeNode() {}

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

type ResultTypeNode struct {
	BaseType TypeNode
	Position int
	Line     int
	Col      int
}

func (r ResultTypeNode) Loc() (int, int, int) {
	return r.Position, r.Line, r.Col
}
func (r ResultTypeNode) typeNode() {}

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

type CreateTaskStmtNode struct {
	Call     CallExprNode
	Position int
	Line     int
	Col      int
}

func (c CreateTaskStmtNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c CreateTaskStmtNode) stmtNode() {}

type QueuePutStmtNode struct {
	Queue    string
	Value    ExprNode
	Position int
	Line     int
	Col      int
}

func (q QueuePutStmtNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueuePutStmtNode) stmtNode() {}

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
	Key      string
	Value    *string
	Iter     ExprNode
	Body     BlockNode
	Async    bool
	Position int
	Line     int
	Col      int
}

func (f ForStmtNode) Loc() (int, int, int) {
	return f.Position, f.Line, f.Col
}
func (f ForStmtNode) stmtNode() {}

type WhileStmtNode struct {
	Cond     ExprNode
	Body     BlockNode
	Position int
	Line     int
	Col      int
}

func (w WhileStmtNode) Loc() (int, int, int) {
	return w.Position, w.Line, w.Col
}
func (w WhileStmtNode) stmtNode() {}

type MatchStmtNode struct {
	Expr     ExprNode
	Cases    []CaseClauseNode
	Position int
	Line     int
	Col      int
}

func (m MatchStmtNode) Loc() (int, int, int) {
	return m.Position, m.Line, m.Col
}
func (m MatchStmtNode) stmtNode() {}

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

type AddTaskGroupStmtNode struct {
	Group    string
	Value    ExprNode
	Position int
	Line     int
	Col      int
}

func (a AddTaskGroupStmtNode) Loc() (int, int, int) {
	return a.Position, a.Line, a.Col
}
func (a AddTaskGroupStmtNode) stmtNode() {}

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

type SelectCaseNode struct {
	Op       QueueOpNode
	Body     []StmtNode
	Default  bool
	Position int
	Line     int
	Col      int
}

func (s SelectCaseNode) Loc() (int, int, int) {
	return s.Position, s.Line, s.Col
}

type QueueOpNode interface {
	transpilers.Node
	queueOpNode()
}

type QueueGetOpNode struct {
	Queue    string
	Position int
	Line     int
	Col      int
}

func (q QueueGetOpNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueueGetOpNode) queueOpNode() {}

type QueueGetAssignOpNode struct {
	Name     string
	Queue    string
	Position int
	Line     int
	Col      int
}

func (q QueueGetAssignOpNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueueGetAssignOpNode) queueOpNode() {}

type CaseClauseNode struct {
	Pattern  ExprNode
	Body     []StmtNode
	Default  bool
	Position int
	Line     int
	Col      int
}

func (c CaseClauseNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}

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
	LIT_BYTES
	LIT_BOOL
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

type CallExprNode struct {
	Fun       string
	TypeParam TypeNode
	Args      []ExprNode
	Position  int
	Line      int
	Col       int
}

func (c CallExprNode) Loc() (int, int, int) {
	return c.Position, c.Line, c.Col
}
func (c CallExprNode) exprNode() {}

type AwaitCallExprNode struct {
	X        CallExprNode
	Position int
	Line     int
	Col      int
}

func (a AwaitCallExprNode) Loc() (int, int, int) {
	return a.Position, a.Line, a.Col
}
func (a AwaitCallExprNode) exprNode() {}

type QueueExprNode struct {
	Type     TypeNode
	Size     ExprNode
	Position int
	Line     int
	Col      int
}

func (q QueueExprNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueueExprNode) exprNode() {}

type QueueGetNode struct {
	Queue    string
	Position int
	Line     int
	Col      int
}

func (q QueueGetNode) Loc() (int, int, int) {
	return q.Position, q.Line, q.Col
}
func (q QueueGetNode) exprNode() {}

type LockExprNode struct {
	Position int
	Line     int
	Col      int
}

func (l LockExprNode) Loc() (int, int, int) {
	return l.Position, l.Line, l.Col
}
func (l LockExprNode) exprNode() {}

type WaitGroupExprNode struct {
	Position int
	Line     int
	Col      int
}

func (w WaitGroupExprNode) Loc() (int, int, int) {
	return w.Position, w.Line, w.Col
}
func (w WaitGroupExprNode) exprNode() {}

type IsInstanceNode struct {
	Value    ExprNode
	Type     TypeNode
	Position int
	Line     int
	Col      int
}

func (i IsInstanceNode) Loc() (int, int, int) {
	return i.Position, i.Line, i.Col
}
func (i IsInstanceNode) exprNode() {}

type ListLiteralNode struct {
	Elems    []ExprNode
	Position int
	Line     int
	Col      int
}

func (l ListLiteralNode) Loc() (int, int, int) {
	return l.Position, l.Line, l.Col
}
func (l ListLiteralNode) exprNode() {}

type DictLiteralNode struct {
	Keys     []ExprNode
	Values   []ExprNode
	Position int
	Line     int
	Col      int
}

func (d DictLiteralNode) Loc() (int, int, int) {
	return d.Position, d.Line, d.Col
}
func (d DictLiteralNode) exprNode() {}
