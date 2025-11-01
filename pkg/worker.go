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
		await []Event,
		done bool,
		err error,
		name string,
		id uint,
	) (bool, error)
	read(id uint) (int, int, string, error)
	update(
		pc int,
		curr_tick int,
		next_tick int,
		await []Event,
		done bool,
		err error,
		id uint,
	) error
	context(id *uint) (Context, uint, error)
	listen(uint, context.Context) (chan PlatformNotification, error)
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
			pc, curr_tick, program, err := platform.read(notification.Notify.target())
			if err != nil {
				notification.Ack(err)
				continue
			}

			ctx, _, err := platform.context(&id)
			if err != nil {
				notification.Ack(err)
				continue
			}

			isolate := NewIsolate(ctx, programs[program], pc, curr_tick)
			done, await := false, []Event(nil)

			err = isolate.notify(notification.Notify)
			if err != nil {
				done, await, err = isolate.step()
			}

			err = platform.update(
				isolate.pc,
				curr_tick,
				isolate.tick,
				await,
				done,
				err,
				id,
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
	ctx, id, err := platform.context(nil)
	if err != nil {
		return 0, false, err
	}

	isolate := NewIsolate(ctx, programs[program], 0, 0)
	done, await, err := isolate.step()

	exists, err := platform.create(isolate.pc, isolate.tick, await, done, err, name, id)
	if err != nil {
		return 0, false, err
	}

	if exists {
		return 0, true, nil
	}

	return id, false, nil
}

func SpawnWorkers(
	parallelism uint,
	platform Platform,
	programs map[string][]Instruction,
) (func(string, string) (uint, bool, error), context.CancelFunc, error) {
	shutdownCtx, shutdown := context.WithCancel(context.Background())

	platformCh, err := platform.listen(parallelism, shutdownCtx)
	if err != nil {
		return nil, shutdown, err
	}

	for range parallelism {
		go worker(shutdownCtx, platformCh, platform, programs)
	}

	create := func(name string, program string) (uint, bool, error) {
		return create(name, program, platform, programs)
	}

	return create, shutdown, nil
}
