package dupher

type Context interface {
	SetVar(name string, value any)
	GetVar(name string) any
	CreateChannel(args ...any) string
}

type Event interface{ eventID() string }

type FutureStatus interface{ isFutureStatus() }
type FuturePending struct{}
type FutureError struct{}
type FutureDone struct{}

func (FuturePending) isFutureStatus() {}
func (FutureDone) isFutureStatus()    {}
func (FutureError) isFutureStatus()   {}

type StartFunc = func(ctx Context) ([]Event, error)
type TriggerFunc = func(ctx Context, event Event) FutureStatus
type Future struct {
	start   StartFunc
	trigger TriggerFunc
}

type Block interface{ isBlock() }
type BodyBlock struct{ stmts []Block }
type BodyLabeledBlock struct {
	label string
	stmts []Block
}
type AwaitBlock struct{ fut Future }
type SyncBlock struct{ stmt func(Context) }
type RetBlock struct{ stmt func(Context) }
type IfBlock struct {
	expr func(Context) bool
	yes  Block
	no   Block
}
type PassBlock struct{}
type GotoBlock struct{ name string }
type ProgramBlock struct{ body Block }

func (BodyBlock) isBlock()        {}
func (BodyLabeledBlock) isBlock() {}
func (AwaitBlock) isBlock()       {}
func (SyncBlock) isBlock()        {}
func (RetBlock) isBlock()         {}
func (IfBlock) isBlock()          {}
func (PassBlock) isBlock()        {}
func (GotoBlock) isBlock()        {}
func (ProgramBlock) isBlock()     {}

func Body(stmts ...Block) BodyBlock {
	return BodyBlock{stmts: stmts}
}
func BodyLabeled(label string, stmts ...Block) BodyLabeledBlock {
	return BodyLabeledBlock{label: label, stmts: stmts}
}
func Await(start StartFunc, trigger TriggerFunc) AwaitBlock {
	return AwaitBlock{fut: Future{start: start, trigger: trigger}}
}
func Sync(stmt func(Context)) SyncBlock {
	return SyncBlock{stmt: stmt}
}
func Ret(stmt func(Context)) RetBlock {
	return RetBlock{stmt: stmt}
}
func If(expr func(Context) bool, yes Block, no Block) IfBlock {
	return IfBlock{expr: expr, yes: yes, no: no}
}
func Pass() PassBlock {
	return PassBlock{}
}
func Goto(name string) GotoBlock {
	return GotoBlock{name: name}
}
func Program(body Block) ProgramBlock {
	return ProgramBlock{body: body}
}

func HttpListen(
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte),
) AwaitBlock {
	return Await(func(ctx Context) ([]Event, error) {
		return []Event{}, nil
	}, func(ctx Context, event Event) FutureStatus {
		ret(ctx, nil)
		return FutureDone{}
	})
}
func HttpRequest(method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte),
) SyncBlock {
	return Sync(func(ctx Context) {
		ret(ctx, nil)
	})
}
func Sleep(duration func(Context) string) AwaitBlock {
	return Await(
		func(ctx Context) ([]Event, error) { return []Event{}, nil },
		func(ctx Context, event Event) FutureStatus { return FutureDone{} },
	)
}
