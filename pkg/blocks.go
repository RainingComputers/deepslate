package dupher

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/RainingComputers/dupher/pkg/platforms"
	"github.com/google/uuid"
)

type Context struct {
	Vars map[string]any
}

func (c Context) SetVar(name string, value any) {
	c.Vars[name] = value
}
func (c Context) GetVar(name string) any {
	return c.Vars[name]
}
func (c Context) GenKey() string {
	return uuid.Must(uuid.NewV7()).String()
}
func (c Context) MillisNow() int64 {
	return time.Now().UnixMilli()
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

func ErrCast(v any) error {
	if v == nil {
		return nil
	}

	return v.(error)
}

func HttpListen(
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte, error),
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
			ret(ctx, nil, errors.New(httpNotify.Err))
			return nil
		}

		ret(ctx, httpNotify.Response, nil)
		return nil
	})
}

func HttpRequest(
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, error),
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
			ret(ctx, nil, errors.New(httpNotify.Err))
			return nil
		}

		ret(ctx, httpNotify.Response, nil)
		return nil
	})
}

func Sleep(duration func(Context) time.Duration) AwaitBlock {
	return Await(
		func(ctx Context) (platforms.Event, error) {
			dur := duration(ctx)
			expire := dur.Milliseconds() + ctx.MillisNow()
			key := ctx.GenKey()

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
	value func(Context) any,
	ret func(Context, []byte, error),
) SyncBlock {
	return Sync(func(ctx Context) {
		v := value(ctx)
		bytes, err := json.Marshal(v)
		ret(ctx, bytes, err)
	})
}

func JsonUnmarshal[T any](
	data func(Context) []byte,
	ret func(Context, T, error),
) SyncBlock {
	return Sync(func(ctx Context) {
		bytes := data(ctx)
		var result T
		err := json.Unmarshal(bytes, &result)
		ret(ctx, result, err)
	})
}
