package deepslate

import (
	"context"
	"time"

	"github.com/RainingComputers/deepslate/pkg/inspector"
	"github.com/RainingComputers/deepslate/pkg/platforms"
	"github.com/RainingComputers/deepslate/pkg/platforms/postgres"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
)

/* -=[ Duration Type Re-exported ]=- */

type Duration = time.Duration

const Second = time.Second

/* -=[ Execution Context ]=- */

type Context = runtime.Context

func GetVar[T any](c Context, name string) T  { return runtime.GetVar[T](c, name) }
func GetError(c Context, name string) *string { return runtime.GetError(c, name) }

/* -=[ Async Primitives ]=- */

type StartFunc = runtime.StartFunc
type TriggerFunc = runtime.TriggerFunc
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
type ProgramBlock = runtime.ProgramBlock

func Body(stmts ...Block) BodyBlock { return runtime.Body(stmts...) }
func BodyLabeled(label string, stmts ...Block) BodyLabeledBlock {
	return runtime.BodyLabeled(label, stmts...)
}
func Await(start StartFunc, trigger TriggerFunc, line int) AwaitBlock {
	return runtime.Await(start, trigger, line)
}
func Sync(stmt func(Context)) SyncBlock { return runtime.Sync(stmt) }
func Ret(stmt func(Context)) RetBlock   { return runtime.Ret(stmt) }
func If(expr func(Context) bool, yes Block, no Block) IfBlock {
	return runtime.If(expr, yes, no)
}
func Pass() PassBlock            { return runtime.Pass() }
func Goto(name string) GotoBlock { return runtime.Goto(name) }
func Program(body Block, source string) ProgramBlock {
	return runtime.Program(body, source)
}

/* -=[ Standard Library Blocks ]=- */

func HttpListen(
	method func(Context) string,
	url func(Context) string,
	ret func(Context, []byte, *string),
	line int,
) AwaitBlock {
	return runtime.HttpListen(method, url, ret, line)
}
func HttpRequest(
	method func(Context) string,
	url func(Context) string,
	headers func(Context) map[string]string,
	data func(Context) []byte,
	ret func(Context, []byte, *string),
	line int,
) AwaitBlock {
	return runtime.HttpRequest(method, url, headers, data, ret, line)
}
func Sleep(duration func(Context) Duration, line int) AwaitBlock {
	return runtime.Sleep(duration, line)
}
func JsonMarshal(
	value func(Context) any,
	ret func(Context, []byte, *string),
) SyncBlock {
	return runtime.JsonMarshal(value, ret)
}
func JsonUnmarshal[T any](
	data func(Context) []byte,
	ret func(Context, T, *string),
) SyncBlock {
	return runtime.JsonUnmarshal(data, ret)
}

/* -=[ Compilation and Instructions ]=- */

type Instruction = runtime.Instruction
type Step = runtime.Step
type Branch = runtime.Branch
type Select = runtime.Select
type Exit = runtime.Exit
type Jump = runtime.Jump
type Nop = runtime.Nop

func Compile(prog ProgramBlock) []Instruction {
	return runtime.Compile(prog)
}

/* -=[ Isolate and Execution ]=- */

type Isolate = runtime.Isolate
type IsolateError = runtime.IsolateError

func NewIsolate(ctx Context, instructions []Instruction, pc int, tick int) *Isolate {
	return runtime.NewIsolate(ctx, instructions, pc, tick)
}

/* -=[ Worker Pool ]=- */

func SpawnWorkers(
	parallelism uint,
	platform platforms.Platform,
	transpiled map[string]ProgramBlock,
) (
	func(string, string) (uint, bool, error),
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

type PlatformInspector = platforms.PlatformInspector

func SpawnInspector(
	platform PlatformInspector,
	addr string,
	shutdownCtx context.Context,
) {
	inspector.SpawnInspector(platform, addr, shutdownCtx)
}
