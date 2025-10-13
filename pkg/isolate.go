package dupher

import "fmt"

type Isolate struct {
	context      Context
	pc           int
	instructions []Instruction
}

type Notify struct {
	idx   int
	event Event
}

func NewIsolate(ctx Context, prog ProgramBlock) *Isolate {
	return &Isolate{
		context:      ctx,
		pc:           0,
		instructions: Compile(prog),
	}
}

func (i *Isolate) Run(not *Notify) (bool, []Event, error) {
	if not != nil {
		err := i.notify(*not)
		if err != nil {
			return false, nil, err
		}
	}

	return i.step()
}

func (i *Isolate) incpc() {
	i.pc++
}

func (i *Isolate) step() (bool, []Event, error) {
	// TODO: error handling Stmt and Pred
	// TODO: line level tracking for errors here
	// TODO: add retries

	if i.pc >= len(i.instructions) {
		return true, nil, nil
	}

	done := func() bool {
		return i.pc >= len(i.instructions)
	}

	switch instr := i.instructions[i.pc].(type) {
	case Step:
		instr.Stmt(i.context)
		i.incpc()
		return done(), nil, nil

	case Branch:
		cond := instr.Pred(i.context)
		if cond {
			i.incpc()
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

		return done(), events, nil

	case Exit:
		i.incpc()
		return done(), nil, nil

	case Jump:
		i.pc = instr.Loc
		return done(), nil, nil

	case Nop:
		i.incpc()
		return done(), nil, nil
	}

	return done(), nil, &IsolateError{
		Message: "unknown Instruction",
	}
}

func (i *Isolate) notify(not Notify) error {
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

	err := sel.Trigger[not.idx](i.context, not.event)
	if err != nil {
		return &IsolateError{
			Message: fmt.Sprintf("Isolate unable to resolve notify: %s", err),
		}
	}

	i.incpc()
	return nil
}
