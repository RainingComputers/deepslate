package dupher

// ----------------------------------------------------------------------------
// Event types that can be awaited

type Event interface {
	eventID() string
}
type HTTPEvent struct{}
type TimerEvent struct{}

func (h *HTTPEvent) eventID() string  { return "" }
func (h *TimerEvent) eventID() string { return "" }

// ----------------------------------------------------------------------------
// Task status for async tasks

type TaskStatus interface {
	isTaskStatus()
}

type TaskPending struct{}
type TaskError struct{ err error }
type TaskDone struct{}

func (TaskPending) isTaskStatus() {}
func (TaskDone) isTaskStatus()    {}
func (TaskError) isTaskStatus()   {}

func (TaskError) error() {}

// ----------------------------------------------------------------------------
// Task context, holds variables and environment for the task

type TaskCtx struct{}

func (ctx TaskCtx) CreateHTTPEvent()      {}
func (ctx TaskCtx) CreateTimerEvent()     {}
func (ctx TaskCtx) SetVar()               {}
func (ctx TaskCtx) GetVar()               {}
func (ctx TaskCtx) CreateChannel() string { return "" }
func (ctx TaskCtx) WorkflowID()           {}
func (ctx TaskCtx) ExecutionID()          {}

// ----------------------------------------------------------------------------
// Task that can yield and resume

type StartFunc = func(ctx TaskCtx) ([]Event, error)
type TriggerFunc = func(ctx TaskCtx, event Event) TaskStatus

type Task struct {
	start   StartFunc
	trigger TriggerFunc
}

// ----------------------------------------------------------------------------
// Expression type and context to evaluate expressions

type ExprCtx struct{}
type Expr = func(ExprCtx) any

func (ctx *ExprCtx) SetVar()      {}
func (ctx *ExprCtx) GetVar()      {}
func (ctx *ExprCtx) WorkflowID()  {}
func (ctx *ExprCtx) ExecutionID() {}

// ----------------------------------------------------------------------------
// Block types to define a program

type Block interface{ isBlock() }
type Body = []Block

type AwaitBlock struct{ task Task }
type SyncBlock struct{ stmt func() }
type IfBlock struct {
	expr Expr
	body Body
}
type ElifBlock struct {
	expr Expr
	body Body
}
type CaseBlock struct {
	isDefault bool
	value     any
	body      Body
}
type SwitchBlock struct {
	expr  Expr
	cases []CaseBlock
}
type WhileBlock struct {
	condn Expr
	body  Body
}
type ForEachBlock struct {
	expr Expr
	body Body
}
type ForBlock struct {
	init   Expr
	condn  Expr
	update Expr
	body   Body
}
type ProgramBlock struct {
	body Body
}

func (AwaitBlock) isBlock()   {}
func (IfBlock) isBlock()      {}
func (ElifBlock) isBlock()    {}
func (CaseBlock) isBlock()    {}
func (SwitchBlock) isBlock()  {}
func (WhileBlock) isBlock()   {}
func (ForBlock) isBlock()     {}
func (ForEachBlock) isBlock() {}
func (ProgramBlock) isBlock() {}

func Await(start StartFunc, trigger TriggerFunc) AwaitBlock {
	return AwaitBlock{task: Task{start: start, trigger: trigger}}
}
func If(expr Expr, body Body) IfBlock                 { return IfBlock{expr: expr, body: body} }
func Elif(expr Expr, body Body) ElifBlock             { return ElifBlock{expr: expr, body: body} }
func Case(value any, body Body) CaseBlock             { return CaseBlock{value: value, body: body} }
func Default(body Body) CaseBlock                     { return CaseBlock{isDefault: true, value: nil, body: body} }
func Switch(expr Expr, cases []CaseBlock) SwitchBlock { return SwitchBlock{expr: expr, cases: cases} }
func While(condn Expr, body Body) WhileBlock          { return WhileBlock{condn: condn, body: body} }
func ForEach(expr Expr, body Body) ForEachBlock       { return ForEachBlock{expr: expr, body: body} }
func For(init Expr, condn Expr, update Expr, body Body) ForBlock {
	return ForBlock{init: init, condn: condn, update: update, body: body}
}
func Program(body Body) ProgramBlock { return ProgramBlock{body: body} }

// ----------------------------------------------------------------------------
// Instructions that the blocks will be compiled to for execution

type Instruction interface{ isInstruction() }

type AwaitInstr struct{ task Task }
type ExprInstr struct{ expr Expr }
type JumpInstr struct{ pos uint }

func (AwaitInstr) isInstruction() {}
func (ExprInstr) isInstruction()  {}
func (JumpInstr) isInstruction()  {}

/* testing */

func createTestFlow() ProgramBlock {
	return Program(Body{
		Await(func(ctx TaskCtx) ([]Event, error) {
			return []Event{}, nil
		}, func(ctx TaskCtx, even Event) TaskStatus {
			return TaskDone{}
		}),
		If(func(ctx ExprCtx) any { return true }, Body{
			While(func(ctx ExprCtx) any { return true }, Body{}),
		}),
		Elif(func(ctx ExprCtx) any { return true }, Body{
			ForEach(func(ctx ExprCtx) any { return true }, Body{}),
			For(
				func(ctx ExprCtx) any { return true },
				func(ctx ExprCtx) any { return true },
				func(ctx ExprCtx) any { return true },
				Body{},
			),
		}),
		Switch(func(ctx ExprCtx) any { return true }, []CaseBlock{
			Case(1, Body{}),
			Case(2, Body{}),
			Case(3, Body{}),
			Default(Body{}),
		}),
		Await(func(ctx TaskCtx) ([]Event, error) {
			return []Event{}, nil
		}, func(ctx TaskCtx, even Event) TaskStatus {
			return TaskDone{}
		}),
	})
}
