package runtime

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

type Context = platforms.Context

func GetVar[T any](c Context, name string) T {
	return platforms.GetVar[T](c, name)
}
func GetError(c Context, name string) *string {
	return platforms.GetError(c, name)
}

type StartFunc = func(ctx Context) (platforms.Event, error)
type TriggerFunc = func(ctx Context, notify platforms.EventNotify) error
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
type AwaitBlock struct {
	line int
	fut  Future
}
type SyncBlock struct{ stmt func(Context) }
type RetBlock struct{ stmt func(Context) }
type IfBlock struct {
	expr func(Context) bool
	yes  Block
	no   Block
}
type PassBlock struct{}
type GotoBlock struct{ name string }
type ProgramBlock struct {
	body   Block
	source string
}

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
func Await(start StartFunc, trigger TriggerFunc, line int) AwaitBlock {
	return AwaitBlock{line: line, fut: Future{start: start, trigger: trigger}}
}

func (a AwaitBlock) Line() int {
	return a.line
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
func Program(body Block, source string) ProgramBlock {
	return ProgramBlock{body: body, source: source}
}

func (p ProgramBlock) Source() string {
	return p.source
}

func HttpListen(
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte, *string),
	line int,
) AwaitBlock {
	return Await(func(ctx Context) (platforms.Event, error) {
		return platforms.HttpListenEvent{
			Method: method(ctx),
			Url:    url(ctx),
		}, nil
	}, func(ctx Context, notify platforms.EventNotify) error {
		httpNotify, ok := notify.(platforms.HttpListenEventNotify)
		if !ok {
			return errors.New("invalid event notify type for HttpListenEvent")
		}

		if httpNotify.Err != "" {
			ret(ctx, nil, &httpNotify.Err)
			return nil
		}

		ret(ctx, httpNotify.Response, nil)
		return nil
	}, line)
}

func HttpRequest(
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, *string),
	line int,
) AwaitBlock {
	return Await(func(ctx Context) (platforms.Event, error) {
		return platforms.HttpRequestEvent{
			Method:  method(ctx),
			Url:     url(ctx),
			Headers: headers(ctx),
			Data:    data(ctx),
		}, nil
	}, func(ctx Context, notify platforms.EventNotify) error {
		httpNotify, ok := notify.(platforms.HttpListenEventNotify)
		if !ok {
			return errors.New("invalid event notify type for HttpRequestEvent")
		}

		if httpNotify.Err != "" {
			ret(ctx, nil, &httpNotify.Err)
			return nil
		}

		ret(ctx, httpNotify.Response, nil)
		return nil
	}, line)
}

func Sleep(duration func(Context) time.Duration, line int) AwaitBlock {
	return Await(
		func(ctx Context) (platforms.Event, error) {
			dur := duration(ctx)
			expire := dur.Milliseconds() + ctx.MillisNow()
			key := "timer-" + ctx.GenKey()

			return platforms.TimerEvent{Id: key, Expire: uint64(expire)}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			_, ok := notify.(platforms.TimerEventNotify)
			if !ok {
				return errors.New("invalid event notify type for TimerEvent")
			}

			return nil
		},
		line,
	)
}

func JsonMarshal(
	value func(Context) any,
	ret func(Context, []byte, *string),
) SyncBlock {
	return Sync(func(ctx Context) {
		v := value(ctx)
		bytes, err := json.Marshal(v)

		var errPtr *string
		if err != nil {
			errMsg := err.Error()
			errPtr = &errMsg
		}

		ret(ctx, bytes, errPtr)
	})
}

func JsonUnmarshal[T any](
	data func(Context) []byte,
	ret func(Context, T, *string),
) SyncBlock {
	return Sync(func(ctx Context) {
		bytes := data(ctx)
		var result T
		err := json.Unmarshal(bytes, &result)

		var errPtr *string
		if err != nil {
			errMsg := err.Error()
			errPtr = &errMsg
		}

		ret(ctx, result, errPtr)
	})
}
