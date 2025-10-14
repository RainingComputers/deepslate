package dupher

import "fmt"

type Isolate struct {
	context      Context
	pc           int
	instructions []Instruction
	awaiting     bool
}

type NotifyIsolate struct {
	idx   int
	event Event
}

func NewIsolate(ctx Context, instructions []Instruction) *Isolate {
	return &Isolate{
		context:      ctx,
		pc:           0,
		instructions: instructions,
		awaiting:     false,
	}
}

func (i *Isolate) Run(notify *NotifyIsolate) (bool, []Event, error) {
	if notify != nil {
		err := i.notify(*notify)
		if err != nil {
			return false, nil, err
		}
	}

	return i.step()
}

func (i *Isolate) step() (bool, []Event, error) {
	// TODO: error handling Stmt and Pred
	// TODO: line level tracking for errors here

	if i.awaiting {
		return false, nil, nil
	}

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
		events := []Event{}

		for _, start := range instr.Start {
			event, err := start(i.context)
			if err != nil {
				return done(), nil, &IsolateError{
					Message: fmt.Sprintf("Isolate unable to await: %s", err),
				}
			}

			events = append(events, event)
		}

		i.awaiting = true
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

func (i *Isolate) notify(notify NotifyIsolate) error {
	if i.pc >= len(i.instructions) {
		return &IsolateError{
			Message: "notified an Isolate that is done",
		}
	}

	sel, ok := i.instructions[i.pc].(Select)
	if !ok {
		return &IsolateError{
			Message: "notified an Isolate that is not awaiting any events",
		}
	}

	err := sel.Trigger[notify.idx](i.context, notify.event)
	if err != nil {
		return &IsolateError{
			Message: fmt.Sprintf("Isolate unable to resolve notify: %s", err),
		}
	}

	i.awaiting = false
	i.pc++
	return nil
}
