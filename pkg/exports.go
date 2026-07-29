package deepslate

import (
	"context"

	"github.com/RainingComputers/deepslate/pkg/inspector"
	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/RainingComputers/deepslate/pkg/platforms/postgres"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
)

/* -=[ Execution Context ]=- */

type Context = runtime.Context

func GetVar[T any](c Context, name string) T { return runtime.GetVar[T](c, name) }
func GetVolatileVar[T any](c Context, name string) T {
	return runtime.GetVolatileVar[T](c, name)
}
func GetError(c Context, name string) *string { return runtime.GetError(c, name) }
func GetReturn[T any](c Context, idx int) T   { return runtime.GetReturn[T](c, idx) }

/* -=[ Async Primitives ]=- */

type StartFunc = runtime.StartFunc
type TriggerFunc = runtime.TriggerFunc
type CalleeDoneTriggerFunc = runtime.CalleeDoneTriggerFunc
type Future = runtime.Future

/* -=[ Program Block Types ]=- */

type Block = runtime.Block
type BodyBlock = runtime.BodyBlock
type BodyLabeledBlock = runtime.BodyLabeledBlock
type AwaitBlock = runtime.AwaitBlock
type SyncBlock = runtime.SyncBlock
type RetBlock = runtime.RetBlock
type IfBlock = runtime.IfBlock
type PassBlock = runtime.PassBlock
type GotoBlock = runtime.GotoBlock
type CallBlock = runtime.CallBlock
type ProgramBlock = runtime.ProgramBlock

type ChanRef[T any] = runtime.ChanRef[T]
type WgRef = runtime.WgRef
type MutexRef = runtime.MutexRef
type WriteRespFuncRef = runtime.WriteRespFuncRef

func Body(line int, stmts ...Block) BodyBlock { return runtime.Body(line, stmts...) }
func BodyLabeled(line int, label string, stmts ...Block) BodyLabeledBlock {
	return runtime.BodyLabeled(line, label, stmts...)
}
func Await(line int, start StartFunc, trigger TriggerFunc) AwaitBlock {
	return runtime.Await(line, start, trigger)
}
func NewFuture(start StartFunc, trigger TriggerFunc) Future {
	return runtime.NewFuture(start, trigger)
}
func AwaitAll(line int, futs ...Future) AwaitBlock {
	return runtime.AwaitAll(line, futs...)
}
func Sync(line int, stmt func(Context)) SyncBlock { return runtime.Sync(line, stmt) }
func Ret(line int, stmt func(Context)) RetBlock   { return runtime.Ret(line, stmt) }
func If(line int, expr func(Context) bool, yes Block, no Block) IfBlock {
	return runtime.If(line, expr, yes, no)
}
func Pass(line int) PassBlock              { return runtime.Pass(line) }
func Goto(line int, name string) GotoBlock { return runtime.Goto(line, name) }
func Impure(line int, stmt func(Context)) AwaitBlock {
	return runtime.Impure(line, stmt)
}
func SubProgram(
	line int, program string, argsFn func(Context) map[string]any,
	ret func(Context, string),
) AwaitBlock {
	return runtime.SubProgram(line, program, argsFn, ret)
}
func Program(body Block, source string, name string) ProgramBlock {
	return runtime.Program(body, source, name)
}
func Chan(line int, ret func(Context, string)) AwaitBlock {
	return runtime.Chan(line, ret)
}
func Send(line int, id func(Context) string, value func(Context) any) AwaitBlock {
	return runtime.Send(line, id, value)
}
func Recv[T any](line int, id func(Context) string, ret func(Context, T)) AwaitBlock {
	return runtime.Recv[T](line, id, ret)
}
func Call(
	line int, label string, program string,
	args func(Context) map[string]any,
	rets []func(Context, Context),
) CallBlock {
	return runtime.Call(line, label, program, args, rets)
}
func RecvAny(
	line int,
	ids []func(Context) string,
	ref func(Context, []byte, int),
	hasDefault bool,
) AwaitBlock {
	return runtime.RecvAny(line, ids, ref, hasDefault)
}
func Deser[T any](line int, data func(Context) []byte, ret func(Context, T)) SyncBlock {
	return runtime.Deser(line, data, ret)
}
func WaitGroup(
	line int, value func(Context) int,
	ret func(Context, string),
) AwaitBlock {
	return runtime.WaitGroup(line, value, ret)
}
func WaitGroupAdd(
	line int, id func(Context) string,
	value func(Context) int,
) AwaitBlock {
	return runtime.WaitGroupAdd(line, id, value)
}
func Done(line int, id func(Context) string) AwaitBlock {
	return runtime.Done(line, id)
}
func Wait(line int, id func(Context) string) AwaitBlock {
	return runtime.Wait(line, id)
}
func MutexCreate(line int, ret func(Context, string)) AwaitBlock {
	return runtime.Mutex(line, ret)
}
func Acquire(line int, id func(Context) string) AwaitBlock {
	return runtime.Acquire(line, id)
}
func Release(line int, id func(Context) string) AwaitBlock {
	return runtime.Release(line, id)
}

/* -=[ Worker Pool ]=- */

func SpawnWorkers(
	parallelism uint,
	platform platforms.Platform,
	transpiled []ProgramBlock,
) (
	func(string, string, map[string]any) (uint, bool, error),
	func(string, string) (any, error),
	func(string) ([]platforms.Trace, error),
	context.CancelFunc,
	error,
) {
	return runtime.SpawnWorkers(parallelism, platform, transpiled)
}

/* -=[ Platforms ]=- */

func NewPostgres(
	id uint,
	dburl string,
	addr string,
	interval uint,
	timerRes uint,
	limit uint,
) (platforms.Platform, error) {
	return postgres.NewPostgres(id, dburl, addr, interval, timerRes, limit)
}

/* -=[ Inspector ]=- */

func SpawnInspector(
	platform platforms.Platform,
	addr string,

) context.CancelFunc {
	return inspector.SpawnInspector(platform, addr)
}
