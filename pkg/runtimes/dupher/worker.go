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
		txn,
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
