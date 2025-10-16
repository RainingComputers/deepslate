package dupher

type Platform interface {
	context() Context
	state(key uint) (string, int, []Event)
	archive(key uint)
	subscribe(key uint, pending []Event)
}

type WorkerRequest interface {
	isWorkerRequest()
}

type EventNotifyRequest struct{ notify EventNotify }
type InstantiateRequest struct{ program string }

func (EventNotifyRequest) isWorkerRequest() {}
func (InstantiateRequest) isWorkerRequest() {}

func workerRequestFunc(request WorkerRequest, programs map[string]ProgramBlock, events chan WorkerRequest, platform Platform) {
	switch request.(type) {
	case InstantiateRequest:
	case EventNotifyRequest:
		notify := request.notify
		key := notify.eventID()
		index := notify.eventIndex()
		program, pc, pending := platform.state(key)
		instructions := Compile(programs[program])
		isolate := NewIsolate(platform.context(), instructions, pc)

		done, pending, err := isolate.Run(&NotifyIsolate{event: pending[index]})
		if err != nil {
			// TODO: log an error
			continue
		}

		if done {
			platform.archive(key)
		} else {
			platform.subscribe(key, pending)
		}
	}
}

func worker(programs map[string]ProgramBlock, events chan EventNotify, platform Platform) {
	for event := range events {

	}
}
