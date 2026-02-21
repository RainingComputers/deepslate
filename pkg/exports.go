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

func Body(line int, stmts ...Block) BodyBlock { return runtime.Body(line, stmts...) }
func BodyLabeled(line int, label string, stmts ...Block) BodyLabeledBlock {
	return runtime.BodyLabeled(line, label, stmts...)
}
func Await(line int, start StartFunc, trigger TriggerFunc) AwaitBlock {
	return runtime.Await(line, start, trigger)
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
) AwaitBlock {
	return runtime.SubProgram(line, program, argsFn)
}
func Program(body Block, source string, name string) ProgramBlock {
	return runtime.Program(body, source, name)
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
