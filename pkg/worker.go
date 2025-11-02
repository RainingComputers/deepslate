package dupher

import "context"

type PlatformNotification struct {
	Ack    func(err error)
	Notify EventNotify
}

type Platform interface {
	create(
		pc int,
		tick int,
		events []Event,
		err error,
		name string,
		allocid uint,
	) (uint, bool, error)
	read(id uint) (int, int, string, Context, error)
	get(name string, var_ string) (any, error)
	update(
		pc int,
		curr_tick int,
		next_tick int,
		events []Event,
		err error,
		id uint,
		ctx Context,
	) error
	allocate() (uint, Context, error)
	listen(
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
			pc, curr_tick, program, ctx, err := platform.read(
				notification.Notify.target(),
			)
			if err != nil {
				notification.Ack(err)
				continue
			}

			isolate := NewIsolate(ctx, programs[program], pc, curr_tick)
			events, err := isolate.Run(notification.Notify)

			err = platform.update(
				isolate.pc,
				curr_tick,
				isolate.tick,
				events,
				err,
				id,
				ctx,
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
	allocid, ctx, err := platform.allocate()
	if err != nil {
		return 0, false, err
	}

	isolate := NewIsolate(ctx, programs[program], 0, 0)
	events, err := isolate.Run(nil)

	id, exists, err := platform.create(
		isolate.pc,
		isolate.tick,
		events,
		err,
		name,
		allocid,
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

	platformCh, err := platform.listen(parallelism, shutdownCtx)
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
		return platform.get(name, var_)
	}

	return create, get, shutdown, nil
}
