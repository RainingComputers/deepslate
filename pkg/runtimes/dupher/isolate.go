package runtime

import (
	"fmt"

	"github.com/RainingComputers/deepslate/pkg/platforms"
)

type Isolate struct {
	context      Context
	pc           int
	tick         int
	instructions []Instruction
}

func NewIsolate(
	ctx Context,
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

func (i *Isolate) Context() Context {
	return i.context
}

func (i *Isolate) lastLine() int {
	if i.pc >= len(i.instructions) {
		return 0
	}

	if sel, ok := i.instructions[i.pc].(Select); ok {
		return sel.Line
	}

	return 0
}

func (i *Isolate) Run(notify platforms.EventNotify) ([]platforms.Event, int, error) {
	if notify != nil {
		err := i.notify(notify)
		if err != nil {
			return nil, 0, err
		}
	}

	done := false
	pending := []platforms.Event(nil)
	err := error(nil)

	for {
		done, pending, err = i.step()
		if err != nil {
			return pending, i.lastLine(), err
		}

		if done || len(pending) > 0 {
			return pending, i.lastLine(), nil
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
