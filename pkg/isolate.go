package dupher

import (
	"fmt"

	"github.com/RainingComputers/dupher/pkg/platforms"
)

type Isolate struct {
	context      *platforms.Context
	pc           int
	tick         int
	instructions []Instruction
}

func NewIsolate(
	ctx *platforms.Context,
	instructions []Instruction,
	pc int,
	tick int,
) *Isolate {
	return &Isolate{
		context:      ctx,
		pc:           pc,
		tick:         tick,
		instructions: instructions,
	}
}

func (i *Isolate) Pc() int {
	return i.pc
}

func (i *Isolate) Tick() int {
	return i.tick
}

func (i *Isolate) Context() *platforms.Context {
	return i.context
}

func (i *Isolate) Run(notify platforms.EventNotify) ([]platforms.Event, error) {
	if notify != nil {
		err := i.notify(notify)
		if err != nil {
			return nil, err
		}
	}

	done := false
	pending := []platforms.Event(nil)
	err := error(nil)

	for {
		done, pending, err = i.step()
		if err != nil {
			return pending, err
		}

		if done || len(pending) > 0 {
			return pending, nil
		}
	}

}

func (i *Isolate) RunStep(notify platforms.EventNotify) (bool, []platforms.Event, error) {
	if notify != nil {
		err := i.notify(notify)
		if err != nil {
			return false, nil, err
		}
	}

	return i.step()
}

func (i *Isolate) step() (done bool, pending []platforms.Event, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &IsolateError{
				Message: fmt.Sprintf("isolate panicked on step: %v", r),
			}
		}
	}()

	done, pending, err = i.stepMaybePanic()
	i.tick++

	return
}

func (i *Isolate) notify(notify platforms.EventNotify) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &IsolateError{
				Message: fmt.Sprintf("isolate panicked on notify: %v", r),
			}
		}
	}()

	err = i.notifyMaybePanic(notify)

	return
}

func (i *Isolate) stepMaybePanic() (bool, []platforms.Event, error) {
	if i.pc >= len(i.instructions) {
		return true, nil, nil
	}

	done := func() bool {
		return i.pc >= len(i.instructions)
	}

	switch instr := i.instructions[i.pc].(type) {
	case Step:
		instr.Stmt(i.context)
		i.pc++
		return done(), nil, nil

	case Branch:
		cond := instr.Pred(i.context)
		if cond {
			i.pc++
			return done(), nil, nil
		}

		i.pc = instr.No
		return done(), nil, nil

	case Select:
		events := []platforms.Event{}

		for _, start := range instr.Start {
			event, err := start(i.context)
			if err != nil {
				return done(), nil, &IsolateError{
					Message: fmt.Sprintf("unable to await: %s", err),
				}
			}

			events = append(events, event)
		}

		return done(), events, nil

	case Exit:
		i.pc++
		return done(), nil, nil

	case Jump:
		i.pc = instr.Loc
		return done(), nil, nil

	case Nop:
		i.pc++
		return done(), nil, nil
	}

	return done(), nil, &IsolateError{
		Message: "unknown Instruction",
	}
}

func (i *Isolate) notifyMaybePanic(notify platforms.EventNotify) error {
	if i.pc >= len(i.instructions) {
		return &IsolateError{
			Message: "isolate is done",
		}
	}

	sel, ok := i.instructions[i.pc].(Select)
	if !ok {
		return &IsolateError{
			Message: "not awaiting any events",
		}
	}

	err := sel.Trigger[notify.Index()](i.context, notify)
	if err != nil {
		return &IsolateError{
			Message: fmt.Sprintf("unable to resolve notify: %s", err),
		}
	}

	i.pc++
	return nil
}
