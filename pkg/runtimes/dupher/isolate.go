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

func (i *Isolate) Line() int {
	return i.lastLine()
}

func (i *Isolate) Context() Context {
	return i.context
}

func (i *Isolate) Run(
	notify platforms.EventNotify,
) ([]platforms.Event, *Enter, int, error) {
	if notify != nil {
		err := i.notify(notify)
		if err != nil {
			return nil, nil, 0, err
		}
	}

	done := false
	pending := []platforms.Event(nil)
	enter := (*Enter)(nil)
	err := error(nil)

	for {
		done, pending, enter, err = i.step()
		if err != nil {
			return pending, enter, i.lastLine(), err
		}

		if done || len(pending) > 0 || enter != nil {
			return pending, enter, i.lastLine(), nil
		}
	}
}

func (i *Isolate) RunStep(
	notify platforms.EventNotify,
) (bool, []platforms.Event, *Enter, error) {
	if notify != nil {
		err := i.notify(notify)
		if err != nil {
			return false, nil, nil, err
		}
	}

	return i.step()
}

func (i *Isolate) lastLine() int {
	if i.pc >= len(i.instructions) {
		return 0
	}

	return i.instructions[i.pc].InstrLine()
}

func (i *Isolate) step() (
	done bool, pending []platforms.Event, enter *Enter, err error,
) {
	defer func() {
		if r := recover(); r != nil {
			err = &IsolateError{
				Message: fmt.Sprintf("isolate panicked on step: %v", r),
			}
		}
	}()

	done, pending, enter, err = i.stepMaybePanic()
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

func (i *Isolate) calleeNotify(calleeCtx Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &IsolateError{
				Message: fmt.Sprintf("isolate panicked on callee notify: %v", r),
			}
		}
	}()

	err = i.calleeNotifyMaybePanic(calleeCtx)

	return
}

func (i *Isolate) stepMaybePanic() (bool, []platforms.Event, *Enter, error) {
	if i.pc >= len(i.instructions) {
		return true, nil, nil, nil
	}

	done := func() bool {
		return i.pc >= len(i.instructions)
	}

	switch instr := i.instructions[i.pc].(type) {
	case Step:
		instr.Stmt(i.context)
		i.pc++
		return done(), nil, nil, nil

	case Branch:
		cond := instr.Pred(i.context)
		if cond {
			i.pc++
			return done(), nil, nil, nil
		}

		i.pc = instr.No
		return done(), nil, nil, nil

	case Select:
		events := []platforms.Event{}

		for _, start := range instr.Start {
			event, err := start(i.context)
			if err != nil {
				return done(), nil, nil, &IsolateError{
					Message: fmt.Sprintf("unable to await: %s", err),
				}
			}

			events = append(events, event)
		}

		return done(), events, nil, nil

	case Enter:
		return done(), nil, &instr, nil

	case Exit:
		i.pc = len(i.instructions)
		return true, nil, nil, nil

	case Jump:
		i.pc = instr.Loc
		return done(), nil, nil, nil

	case Nop:
		i.pc++
		return done(), nil, nil, nil
	}

	return done(), nil, nil, &IsolateError{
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

func (i *Isolate) calleeNotifyMaybePanic(calleeCtx Context) error {
	if i.pc >= len(i.instructions) {
		return &IsolateError{
			Message: "isolate is done",
		}
	}

	enter, ok := i.instructions[i.pc].(Enter)
	if !ok {
		return &IsolateError{
			Message: "not awaiting a call",
		}
	}

	enter.CalleeDone(i.context, calleeCtx)

	i.pc++
	return nil
}
