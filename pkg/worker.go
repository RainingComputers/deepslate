package dupher

import (
	"context"
)

type PlatformNotification struct {
	Ack    func(err error)
	Notify EventNotify
}

type Platform interface {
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
	Read(id uint) (int, int, string, Context, error)
	Get(name string, var_ string) (any, error)
	Update(
		pc int,
		curr_tick int,
		next_tick int,
		events []Event,
		err error,
		id uint,
		ctx Context,
	) error
	Allocate() (uint, Context, error)
	Listen(
		parallelism uint,
		shutdownCtx context.Context,
	) (chan PlatformNotification, error)
}

func worker(
	shutdownCtx context.Context,
	platformCh chan PlatformNotification,
	platform Platform,
	programs map[string][]Instruction,
) {
	for {
		select {
		case notification := <-platformCh:
			id := notification.Notify.target()
			pc, curr_tick, program, ctx, err := platform.Read(
				notification.Notify.target(),
			)
			if err != nil {
				notification.Ack(err)
				continue
			}

			isolate := NewIsolate(ctx, programs[program], pc, curr_tick)
			events, isolateErr := isolate.Run(notification.Notify)

			err = platform.Update(
				isolate.Pc(),
				curr_tick,
				isolate.Tick(),
				events,
				isolateErr,
				id,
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
	context.CancelFunc,
	error,
) {
	shutdownCtx, shutdown := context.WithCancel(context.Background())

	platformCh, err := platform.Listen(parallelism, shutdownCtx)
	if err != nil {
		return nil, nil, shutdown, err
	}

	for range parallelism {
		go worker(shutdownCtx, platformCh, platform, programs)
	}

	create := func(name string, program string) (uint, bool, error) {
		return create(name, program, platform, programs)
	}

	get := func(name string, var_ string) (any, error) {
		return platform.Get(name, var_)
	}

	return create, get, shutdown, nil
}
