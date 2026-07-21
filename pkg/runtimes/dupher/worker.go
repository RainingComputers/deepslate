package runtime

import (
	"context"
	"fmt"
	"slices"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func newIsolates(
	pc []int,
	tick []int,
	program []string,
	ctx []platforms.Context,
	programs map[string][]Instruction,
) []*Isolate {
	isolates := make([]*Isolate, len(program))
	for i := range program {
		isolates[i] = NewIsolate(ctx[i], programs[program[i]], pc[i], tick[i])
	}

	return isolates
}

func destructureIsolates(
	isolates []*Isolate,
	program []string,
	sources map[string]string,
) ([]int, []int, []int, []string, []string, []platforms.Context) {
	pc := make([]int, len(isolates))
	line := make([]int, len(isolates))
	tick := make([]int, len(isolates))
	source := make([]string, len(isolates))
	ctx := make([]platforms.Context, len(isolates))

	for i, isolate := range isolates {
		pc[i] = isolate.Pc()
		line[i] = isolate.Line()
		tick[i] = isolate.Tick()
		ctx[i] = isolate.Context()
		source[i] = sources[program[i]]
	}

	return pc, line, tick, program, source, ctx
}

func calleeContext(args map[string]any) Context {
	return platforms.Context{
		Vars:         args,
		VarsSer:      make(map[string][]byte),
		VarsVolatile: make(map[string]any),
	}
}

func runStack(
	pc []int,
	tick []int,
	program []string,
	ctx []platforms.Context,
	notify platforms.EventNotify,
	programs map[string][]Instruction,
	sources map[string]string,
	maxStackDepth int,
) ([]int, []int, []int, []string, []string, []platforms.Context,
	[]platforms.Event, error,
) {
	program = slices.Clone(program)

	isolates := newIsolates(pc, tick, program, ctx, programs)

	done := func(events []platforms.Event, err error) (
		[]int, []int, []int, []string, []string, []platforms.Context,
		[]platforms.Event, error,
	) {
		outPC, outLine, outTick, outProgram, outSource, outCtx := destructureIsolates(
			isolates, program, sources,
		)

		return outPC, outLine, outTick, outProgram, outSource, outCtx, events, err
	}

	runTop := func(
		notify platforms.EventNotify,
	) (bool, []platforms.Event, error) {
		top := len(isolates) - 1

		events, enter, _, err := isolates[top].Run(notify)
		if err != nil || len(events) > 0 {
			return true, events, err
		}

		if enter == nil {
			if len(isolates) == 1 {
				return true, nil, nil
			}

			calleeCtx := isolates[top].Context()
			isolates, program = isolates[:top], program[:top]

			err = isolates[top-1].calleeNotify(calleeCtx)
			if err != nil {
				return true, nil, err
			}

			return false, nil, nil
		}

		if len(isolates) >= maxStackDepth {
			return true, nil, &IsolateError{
				Message: fmt.Sprintf(
					"call stack deeper than %d frames", maxStackDepth,
				),
			}
		}

		instructions, ok := programs[enter.Program]
		if !ok {
			return true, nil, &IsolateError{
				Message: fmt.Sprintf("unknown program %s", enter.Program),
			}
		}

		calleeCtx := calleeContext(enter.Args(isolates[top].Context()))

		isolates = append(isolates, NewIsolate(calleeCtx, instructions, 0, 0))
		program = append(program, enter.Program)

		return false, nil, nil
	}

	for {
		stop, events, err := runTop(notify)
		notify = nil

		if stop {
			return done(events, err)
		}
	}
}

func worker(
	platformCh chan platforms.PlatformNotification,
	platform platforms.Platform,
	programs map[string][]Instruction,
	sources map[string]string,
	shutdownCtx context.Context,
) {
	for {
		select {
		case notification := <-platformCh:
			pc, line, tick, program, source, ctx, events, isolateErr := runStack(
				notification.PC,
				notification.Tick,
				notification.Program,
				notification.Ctx,
				notification.Notify,
				programs,
				sources,
				platform.MaxStackDepth(),
			)

			txn, err := platform.Update(
				notification, pc, line, tick, program, source, ctx,
				events, isolateErr,
			)
			notification.Ack(txn, err)

		case <-shutdownCtx.Done():
			return
		}
	}
}

func spawn(
	name string,
	program string,
	ctx platforms.Context,
	platform platforms.Platform,
	programs map[string][]Instruction,
	sources map[string]string,
	txn any,
) (uint, bool, error) {
	allocid, err := platform.Allocate()
	if err != nil {
		return 0, false, err
	}

	pc, line, tick, programOut, source, ctxOut, events, isolateErr := runStack(
		[]int{0},
		[]int{0},
		[]string{program},
		[]platforms.Context{ctx},
		nil,
		programs,
		sources,
		platform.MaxStackDepth(),
	)

	id, exists, err := platform.Spawn(
		pc, line, tick, programOut, source, ctxOut,
		events, isolateErr, name, "go", allocid, txn,
	)
	if err != nil {
		return 0, false, err
	}

	return id, exists, nil
}

func compile(
	transpiled []ProgramBlock,
) (map[string]string, map[string][]Instruction) {
	sources := make(map[string]string)
	programs := make(map[string][]Instruction)

	for _, prog := range transpiled {
		sources[prog.Name] = prog.Source
		programs[prog.Name] = Compile(prog)
	}

	return sources, programs
}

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
	sources, programs := compile(transpiled)

	shutdownCtx, shutdown := context.WithCancel(context.Background())

	spawnFn := func(
		name string, program string, flowargs map[string]any,
	) (uint, bool, error) {
		ctx := platforms.Context{
			Vars:         flowargs,
			VarsSer:      make(map[string][]byte),
			VarsVolatile: make(map[string]any),
		}
		return spawn(name, program, ctx, platform, programs, sources, nil)
	}

	spawnChildFn := func(name string, program string, args []byte, txn any) error {
		ctx, err := platforms.DeserCtx(args)
		if err != nil {
			return err
		}

		_, _, err = spawn(name, program, ctx, platform, programs, sources, txn)
		return err
	}

	get := func(name string, var_ string) (any, error) {
		return platform.GetVar(name, var_)
	}

	trace := func(name string) ([]platforms.Trace, error) {
		return platform.GetTrace(name)
	}

	platformCh, err := platform.Listen(parallelism, spawnChildFn, shutdownCtx)
	if err != nil {
		return nil, nil, nil, shutdown, err
	}

	for range parallelism {
		go worker(platformCh, platform, programs, sources, shutdownCtx)
	}

	return spawnFn, get, trace, shutdown, nil
}
