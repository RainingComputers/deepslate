package dupher

import (
	"context"
)

type PlatformNotification struct {
	Ack     func(err error)
	Notify  EventNotify
	ID      uint
	PC      int
	Tick    int
	Program string
	Ctx     Context
	Arrival uint64
}

type Platform interface {
	Allocate() (uint, Context, error)
	Create(
		pc int,
		tick int,
		events []Event,
		err error,
		name string,
		program string,
		allocid uint,
		ctx Context,
	) (uint, bool, error)
	Update(
		notification PlatformNotification,
		pc int,
		next_tick int,
		events []Event,
		err error,
		ctx Context,
	) error
	GetVar(name string, var_ string) (any, error)
	GetTrace(name string) ([]Trace, error)
	Listen(
		parallelism uint,
		shutdownCtx context.Context,
	) (chan PlatformNotification, error)
}

func worker(
	platformCh chan PlatformNotification,
	platform Platform,
	programs map[string][]Instruction,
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
			events, isolateErr := isolate.Run(notification.Notify)

			err := platform.Update(
				notification,
				isolate.Pc(),
				isolate.Tick(),
				events,
				isolateErr,
				isolate.Context(),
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
	platform Platform,
	programs map[string][]Instruction,
) (uint, bool, error) {
	allocid, ctx, err := platform.Allocate()
	if err != nil {
		return 0, false, err
	}

	isolate := NewIsolate(ctx, programs[program], 0, 0)
	events, err := isolate.Run(nil)

	id, exists, err := platform.Create(
		isolate.pc,
		isolate.tick,
		events,
		err,
		name,
		program,
		allocid,
		isolate.context,
	)
	if err != nil {
		return 0, false, err
	}

	return id, exists, nil
}

func SpawnWorkers(
	parallelism uint,
	platform Platform,
	programs map[string][]Instruction,
) (
	func(string, string) (uint, bool, error),
	func(string, string) (any, error),
	func(string) ([]Trace, error),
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

	trace := func(name string) ([]Trace, error) {
		return platform.GetTrace(name)
	}

	return create, get, trace, shutdown, nil
}
