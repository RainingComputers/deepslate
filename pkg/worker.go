package dupher

import "log"

type Platform interface {
	context() Context
	state(id uint) (string, int)
	create() uint
	archive(id uint)
	subscribe(id uint, pending []Event)
	listen() chan EventNotify
}

type WorkerRequest interface {
	isWorkerRequest()
}

type EventNotifyRequest struct{ notify EventNotify }
type InstantiateRequest struct{ program string }

func (r EventNotifyRequest) isWorkerRequest() {}
func (r InstantiateRequest) isWorkerRequest() {}

func runIsolate(isolate Isolate, notify EventNotify, id uint, platform Platform) {
	done, pending, err := isolate.Run(notify)
	if err != nil {
		log.Println(err)
		return
	}

	if done {
		platform.archive(id)
	} else {
		platform.subscribe(id, pending)
	}
}

func worker(requests chan WorkerRequest, programs map[string]ProgramBlock, platform Platform) {
	for request := range requests {
		switch r := request.(type) {
		case InstantiateRequest:
			program := r.program
			instructions := Compile(programs[program])
			isolate := NewIsolate(platform.context(), instructions, 0)
			key := platform.create()

			runIsolate(*isolate, nil, key, platform)

		case EventNotifyRequest:
			notify := r.notify
			key := notify.target()
			program, pc := platform.state(key)
			instructions := Compile(programs[program])
			isolate := NewIsolate(platform.context(), instructions, pc)

			runIsolate(*isolate, notify, key, platform)
		}
	}
}

func StartWorkers(parallelism uint, requests chan WorkerRequest, programs map[string]ProgramBlock, platform Platform) {
	for range parallelism {
		go worker(requests, programs, platform)
	}
}
