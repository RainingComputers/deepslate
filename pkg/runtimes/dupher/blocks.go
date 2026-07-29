package runtime

import (
	"fmt"

	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/vmihailenco/msgpack/v5"
)

type Context = platforms.Context
type ChanRef[T any] = string
type WgRef = string
type MutexRef = string
type WriteRespFuncRef func(status int, data []byte)

func GetVar[T any](c Context, name string) T {
	return platforms.GetVar[T](c, name)
}
func GetVolatileVar[T any](c Context, name string) T {
	return platforms.GetVolatileVar[T](c, name)
}
func GetReturn[T any](c Context, idx int) T {
	name := fmt.Sprintf("__return_%d__", idx)
	return platforms.GetVar[T](c, name)
}
func GetError(c Context, name string) *string {
	return platforms.GetError(c, name)
}

type StartFunc = func(ctx Context) (platforms.Event, error)
type TriggerFunc = func(ctx Context, notify platforms.EventNotify) error
type CalleeDoneTriggerFunc = func(ctx Context, calleeCtx Context)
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
	futs []Future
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
type CallBlock struct {
	label      string
	line       int
	program    string
	args       func(Context) map[string]any
	calleeDone CalleeDoneTriggerFunc
}
type ProgramBlock struct {
	body   Block
	Source string
	Name   string
}

func (BodyBlock) isBlock()        {}
func (BodyLabeledBlock) isBlock() {}
func (AwaitBlock) isBlock()       {}
func (SyncBlock) isBlock()        {}
func (RetBlock) isBlock()         {}
func (IfBlock) isBlock()          {}
func (PassBlock) isBlock()        {}
func (GotoBlock) isBlock()        {}
func (CallBlock) isBlock()        {}
func (ProgramBlock) isBlock()     {}

func Body(line int, stmts ...Block) BodyBlock {
	return BodyBlock{line: line, stmts: stmts}
}

func BodyLabeled(line int, label string, stmts ...Block) BodyLabeledBlock {
	return BodyLabeledBlock{label: label, line: line, stmts: stmts}
}

func Await(line int, start StartFunc, trigger TriggerFunc) AwaitBlock {
	return AwaitBlock{line: line, futs: []Future{{start: start, trigger: trigger}}}
}

func NewFuture(start StartFunc, trigger TriggerFunc) Future {
	return Future{start: start, trigger: trigger}
}

func AwaitAll(line int, futs ...Future) AwaitBlock {
	return AwaitBlock{line: line, futs: futs}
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

func Impure(line int, stmt func(Context)) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			key := "checkpoint-" + ctx.GenKey()

			return platforms.CheckpointEvent{Id: key}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			stmt(ctx)
			return nil
		},
	)
}

func SubProgram(
	line int, program string, argsFn func(Context) map[string]any,
	ret func(Context, string),
) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			args := argsFn(ctx)
			childCtx := platforms.Context{
				Vars:         args,
				VarsSer:      make(map[string][]byte),
				VarsVolatile: make(map[string]any),
			}
			serArgs, err := platforms.SerCtx(childCtx)
			if err != nil {
				return nil, err
			}

			key := "spawn-" + program + "-" + ctx.GenKey()

			ret(ctx, key)

			return platforms.SpawnEvent{
				Id:      key,
				Program: program,
				Name:    key,
				Args:    serArgs,
			}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Chan(line int, ret func(Context, string)) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			key := "chan-" + ctx.GenKey()

			ret(ctx, key)

			return platforms.ChannelCreateEvent{Id: key}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Send(line int, id func(Context) string, value func(Context) any) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			data, err := msgpack.Marshal(value(ctx))
			if err != nil {
				return nil, err
			}

			return platforms.ChannelSendEvent{
				Id:    id(ctx),
				Value: data,
			}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Recv[T any](line int, id func(Context) string, ret func(Context, T)) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.ChannelRecvEvent{Id: id(ctx)}, nil
		},
		func(ctx Context, notify platforms.EventNotify) error {
			recvNotify, ok := notify.(platforms.ChannelRecvEventNotify)
			if ok {
				var v T
				if err := msgpack.Unmarshal(recvNotify.Value, &v); err != nil {
					return err
				}

				ret(ctx, v)
			}
			return nil
		},
	)
}

func WaitGroup(
	line int, value func(Context) int,
	ret func(Context, string),
) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			key := "wg-" + ctx.GenKey()

			ret(ctx, key)

			return platforms.WaitGroupCreateEvent{
				Id:    key,
				Value: value(ctx),
			}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func WaitGroupAdd(
	line int, id func(Context) string,
	value func(Context) int,
) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.WaitGroupAddEvent{
				Id:    id(ctx),
				Value: value(ctx),
			}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Done(line int, id func(Context) string) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.WaitGroupDoneEvent{Id: id(ctx)}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Wait(line int, id func(Context) string) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.WaitGroupWaitEvent{Id: id(ctx)}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Mutex(line int, ret func(Context, string)) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			key := "mutex-" + ctx.GenKey()

			ret(ctx, key)

			return platforms.MutexCreateEvent{Id: key}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Acquire(line int, id func(Context) string) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.MutexAcquireEvent{Id: id(ctx)}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Release(line int, id func(Context) string) AwaitBlock {
	return Await(line,
		func(ctx Context) (platforms.Event, error) {
			return platforms.MutexReleaseEvent{Id: id(ctx)}, nil
		},
		func(ctx Context, _ platforms.EventNotify) error {
			return nil
		},
	)
}

func Call(
	line int,
	label string,
	program string,
	args func(Context) map[string]any,
	rets []func(Context, Context),
) CallBlock {
	return CallBlock{
		label:   label,
		line:    line,
		program: program,
		args:    args,
		calleeDone: func(ctx Context, calleeCtx Context) {
			for _, ret := range rets {
				ret(ctx, calleeCtx)
			}
		},
	}
}

func RecvAny(
	line int,
	ids []func(Context) string,
	ref func(Context, []byte, int),
	hasDefault bool,
) AwaitBlock {
	futs := make([]Future, len(ids))
	for idx, id := range ids {
		futs[idx] = Future{
			start: func(ctx Context) (platforms.Event, error) {
				return platforms.ChannelRecvEvent{Id: id(ctx)}, nil
			},
			trigger: func(ctx Context, notify platforms.EventNotify) error {
				recvNotify, ok := notify.(platforms.ChannelRecvEventNotify)
				if ok {
					ref(ctx, recvNotify.Value, idx)
				}
				return nil
			},
		}
	}

	if hasDefault {
		defaultIdx := len(ids)
		futs = append(futs, Future{
			start: func(ctx Context) (platforms.Event, error) {
				key := "select-default-" + ctx.GenKey()
				return platforms.CheckpointEvent{Id: key}, nil
			},
			trigger: func(ctx Context, _ platforms.EventNotify) error {
				ref(ctx, nil, defaultIdx)
				return nil
			},
		})
	}

	return AwaitBlock{line: line, futs: futs}
}

func Deser[T any](line int, data func(Context) []byte, ret func(Context, T)) SyncBlock {
	return Sync(line, func(ctx Context) {
		var v T
		msgpack.Unmarshal(data(ctx), &v)
		ret(ctx, v)
	})
}

func Program(body Block, source string, name string) ProgramBlock {
	return ProgramBlock{body: body, Source: source, Name: name}
}
