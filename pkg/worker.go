package dupher

import (
	"context"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

func normCtx(ctx platforms.NormContext) Context {
	return Context{Vars: ctx.Vars}
}

func denormCtx(ctx Context) platforms.NormContext {
	return platforms.NormContext{Vars: ctx.Vars}
}

func worker(
	platformCh chan platforms.PlatformNotification,
	platform platforms.Platform,
	programs map[string][]Instruction,
	shutdownCtx context.Context,
) {
	for {
		select {
		case notification := <-platformCh:
			isolate := NewIsolate(
				normCtx(notification.Ctx),
				programs[notification.Program],
				notification.PC,
				notification.Tick,
			)
			events, isolateErr := isolate.Run(notification.Notify)

			err := platform.Update(
				notification,
				isolate.Pc(),
				isolate.Tick(),
				events,
				isolateErr,
				denormCtx(isolate.Context()),
			)
			notification.Ack(err)

		case <-shutdownCtx.Done():
			return
		}
	}

}

func create(
	name string,
	program string,
	platform platforms.Platform,
	programs map[string][]Instruction,
) (uint, bool, error) {
	allocid, ctx, err := platform.Allocate()
	if err != nil {
		return 0, false, err
	}

	isolate := NewIsolate(normCtx(ctx), programs[program], 0, 0)
	events, err := isolate.Run(nil)

	id, exists, err := platform.Create(
		isolate.pc,
		isolate.tick,
		events,
		err,
		name,
		program,
		allocid,
		denormCtx(isolate.context),
	)
	if err != nil {
		return 0, false, err
	}

	return id, exists, nil
}

func SpawnWorkers(
	parallelism uint,
	platform platforms.Platform,
	programs map[string][]Instruction,
) (
	func(string, string) (uint, bool, error),
	func(string, string) (any, error),
	func(string) ([]platforms.Trace, error),
	context.CancelFunc,
	error,
) {
	shutdownCtx, shutdown := context.WithCancel(context.Background())

	platformCh, err := platform.Listen(parallelism, shutdownCtx)
	if err != nil {
		return nil, nil, nil, shutdown, err
	}

	for range parallelism {
		go worker(platformCh, platform, programs, shutdownCtx)
	}

	create := func(name string, program string) (uint, bool, error) {
		return create(name, program, platform, programs)
	}

	get := func(name string, var_ string) (any, error) {
		return platform.GetVar(name, var_)
	}

	trace := func(name string) ([]platforms.Trace, error) {
		return platform.GetTrace(name)
	}

	return create, get, trace, shutdown, nil
}
