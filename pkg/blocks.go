package dupher

type Context interface {
	SetVar(name string, value any)
	GetVar(name string) any
	CreateChannel(args ...any) string
}

type Event interface{ key() string }
type HttpEvent struct {
	method  string
	url     string
	headers map[string]string
	data    []byte
}
type TimerEvent struct {
	expire string
}

func (e HttpEvent) key() string  { return e.method }
func (e TimerEvent) key() string { return e.expire }

type EventNotify interface {
	target() uint
	index() uint
}
type HttpEventNotify struct {
	Targ     uint
	Idx      uint
	Response []byte
}
type TimerEventNotify struct {
	Targ uint
	Idx  uint
}

func (e HttpEventNotify) target() uint  { return e.Targ }
func (e TimerEventNotify) target() uint { return e.Targ }
func (e HttpEventNotify) index() uint   { return e.Idx }
func (e TimerEventNotify) index() uint  { return e.Idx }

type StartFunc = func(ctx Context) (Event, error)
type TriggerFunc = func(ctx Context, notify EventNotify) error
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
	ret func(Context, []byte, error),
) AwaitBlock {
	return Await(func(ctx Context) (Event, error) {
		return HttpEvent{
			method:  method(ctx),
			url:     url(ctx),
			headers: headers(ctx),
			data:    data(ctx),
		}, nil
	}, func(ctx Context, notify EventNotify) error {
		ret(ctx, nil, nil)
		return nil
	})
}
func HttpRequest(
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, error),
) SyncBlock {
	return Sync(func(ctx Context) {
		ret(ctx, nil, nil)
	})
}
func Sleep(duration func(Context) string) AwaitBlock {
	return Await(
		func(ctx Context) (Event, error) { return TimerEvent{expire: duration(ctx)}, nil },
		func(ctx Context, notify EventNotify) error { return nil },
	)
}
