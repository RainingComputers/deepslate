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
	) error
	read(id uint) (int, int, string)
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
	listen(uint) (chan PlatformNotification, error)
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
			pc, curr_tick, program := platform.read(notification.Notify.target())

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
) (uint, error) {
	ctx, id, err := platform.context(nil)
	if err != nil {
		return 0, err
	}

	isolate := NewIsolate(ctx, programs[program], 0, 0)
	done, await, err := isolate.step()

	err = platform.create(isolate.pc, isolate.tick, await, done, err, name, id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func SpawnWorkers(
	parallelism uint,
	platform Platform,
	programs map[string][]Instruction,
) (func(string, string) (uint, error), context.CancelFunc, error) {
	platformCh, err := platform.listen(parallelism)
	if err != nil {
		return nil, nil, err
	}

	shutdownCtx, shutdown := context.WithCancel(context.Background())

	for range parallelism {
		go worker(shutdownCtx, platformCh, platform, programs)
	}

	create := func(name string, program string) (uint, error) {
		return create(name, program, platform, programs)
	}

	return create, shutdown, nil
}
