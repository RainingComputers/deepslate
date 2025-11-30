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
type BodyBlock struct {
	line  int
	stmts []Block
}
type BodyLabeledBlock struct {
	label string
	line  int
	stmts []Block
}
type AwaitBlock struct {
	line int
	fut  Future
}
type SyncBlock struct {
	line int
	stmt func(Context)
}
type RetBlock struct {
	line int
	stmt func(Context)
}
type IfBlock struct {
	line int
	expr func(Context) bool
	yes  Block
	no   Block
}
type PassBlock struct {
	line int
}
type GotoBlock struct {
	line int
	name string
}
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

func (p ProgramBlock) Source() string {
	return p.source
}

func Body(line int, stmts ...Block) BodyBlock {
	return BodyBlock{line: line, stmts: stmts}
}
func BodyLabeled(line int, label string, stmts ...Block) BodyLabeledBlock {
	return BodyLabeledBlock{label: label, line: line, stmts: stmts}
}
func Await(line int, start StartFunc, trigger TriggerFunc) AwaitBlock {
	return AwaitBlock{line: line, fut: Future{start: start, trigger: trigger}}
}
func Sync(line int, stmt func(Context)) SyncBlock {
	return SyncBlock{line: line, stmt: stmt}
}
func Ret(line int, stmt func(Context)) RetBlock {
	return RetBlock{line: line, stmt: stmt}
}
func If(line int, expr func(Context) bool, yes Block, no Block) IfBlock {
	return IfBlock{line: line, expr: expr, yes: yes, no: no}
}
func Pass(line int) PassBlock {
	return PassBlock{line: line}
}
func Goto(line int, name string) GotoBlock {
	return GotoBlock{line: line, name: name}
}
func Program(body Block, source string) ProgramBlock {
	return ProgramBlock{body: body, source: source}
}

func HttpListen(
	line int,
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte, *string),
) AwaitBlock {
	return Await(line, func(ctx Context) (platforms.Event, error) {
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
	})
}

func HttpRequest(
	line int,
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, *string),
) AwaitBlock {
	return Await(line, func(ctx Context) (platforms.Event, error) {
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
	})
}

func Sleep(line int, duration func(Context) time.Duration) AwaitBlock {
	return Await(
		line,
		func(ctx Context) (platforms.Event, error) {
			dur := duration(ctx)
			expire := dur.Milliseconds() + ctx.MillisNow()
			key := "timer-" + dur.String() + "-" + ctx.GenKey()

			return platforms.TimerEvent{Id: key, Expire: uint64(expire)}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			_, ok := notify.(platforms.TimerEventNotify)
			if !ok {
				return errors.New("invalid event notify type for TimerEvent")
			}

			return nil
		},
	)
}

func JsonMarshal(
	line int,
	value func(Context) any,
	ret func(Context, []byte, *string),
) SyncBlock {
	return Sync(line, func(ctx Context) {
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
	line int,
	data func(Context) []byte,
	ret func(Context, T, *string),
) SyncBlock {
	return Sync(line, func(ctx Context) {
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
