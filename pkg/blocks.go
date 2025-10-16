package dupher

// TODO: add errors to this functions
type Context interface {
	SetVar(name string, value any)
	GetVar(name string) any
	CreateChannel(args ...any) string
}

type Event interface{ isEvent() }
type HttpEvent struct {
	method  string
	url     string
	headers map[string]string
	data    []byte
}
type TimerEvent struct {
	expire string
}

func (e HttpEvent) isEvent()  {}
func (e TimerEvent) isEvent() {}

type EventNotify interface {
	eventID() uint
	eventIndex() uint
}
type HttpEventNotify struct {
	id       uint
	idx      uint
	response []byte
}
type TimerEventNotify struct {
	id  uint
	idx uint
}

func (e HttpEventNotify) eventID() uint     { return e.id }
func (e TimerEventNotify) eventID() uint    { return e.id }
func (e HttpEventNotify) eventIndex() uint  { return e.idx }
func (e TimerEventNotify) eventIndex() uint { return e.idx }

type StartFunc = func(ctx Context) (Event, error)
type TriggerFunc = func(ctx Context, event Event) error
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
	}, func(ctx Context, event Event) error {
		ret(ctx, nil, nil)
		return nil
	})
}
func HttpRequest(method func(Context) string,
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
		func(ctx Context, event Event) error { return nil },
	)
}
