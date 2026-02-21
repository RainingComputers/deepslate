package runtime

import (
	"context"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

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
			isolate := NewIsolate(
				notification.Ctx,
				programs[notification.Program],
				notification.PC,
				notification.Tick,
			)
			events, line, isolateErr := isolate.Run(notification.Notify)

			txn, err := platform.Update(
				notification,
				isolate.Pc(),
				line,
				isolate.Tick(),
				events,
				isolateErr,
				sources[notification.Program],
				isolate.Context(),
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
	flowargs map[string]any,
	platform platforms.Platform,
	programs map[string][]Instruction,
	sources map[string]string,
) (uint, bool, error) {
	allocid, err := platform.Allocate()
	if err != nil {
		return 0, false, err
	}

	ctx := platforms.Context{Vars: flowargs}
	isolate := NewIsolate(ctx, programs[program], 0, 0)
	events, line, err := isolate.Run(nil)

	id, exists, err := platform.Spawn(
		isolate.pc,
		line,
		isolate.tick,
		events,
		err,
		name,
		program,
		sources[program],
		"go",
		allocid,
		isolate.context,
	)
	if err != nil {
		return 0, false, err
	}

	return id, exists, nil
}

func compile(
	transpiled map[string]ProgramBlock,
) (map[string]string, map[string][]Instruction) {
	sources := make(map[string]string)
	programs := make(map[string][]Instruction)

	for name, prog := range transpiled {
		sources[name] = prog.Source()
		programs[name] = Compile(prog)
	}

	return sources, programs
}

func SpawnWorkers(
	parallelism uint,
	platform platforms.Platform,
	transpiled map[string]ProgramBlock,
) (
	func(string, string, map[string]any) (uint, bool, error),
	func(string, string) (any, error),
	func(string) ([]platforms.Trace, error),
	context.CancelFunc,
	error,
) {
	sources, programs := compile(transpiled)

	shutdownCtx, shutdown := context.WithCancel(context.Background())

	platformCh, err := platform.Listen(parallelism, shutdownCtx)
	if err != nil {
		return nil, nil, nil, shutdown, err
	}

	for range parallelism {
		go worker(platformCh, platform, programs, sources, shutdownCtx)
	}
	spawnFn := func(
		name string,
		program string,
		flowargs map[string]any,
	) (uint, bool, error) {
		return spawn(
			name, program, flowargs,
			platform, programs, sources,
		)
	}

	get := func(name string, var_ string) (any, error) {
		return platform.GetVar(name, var_)
	}

	trace := func(name string) ([]platforms.Trace, error) {
		return platform.GetTrace(name)
	}

	return spawnFn, get, trace, shutdown, nil
}
