package dupher

import (
	"fmt"
	"testing"
)

type testContext struct {
	vars map[string]any
}

func (c *testContext) SetVar(name string, value any) {
	if c.vars == nil {
		c.vars = make(map[string]any)
	}
	c.vars[name] = value
}

func (c *testContext) GetVar(name string) any {
	return c.vars[name]
}

func (c *testContext) CreateChannel(args ...any) string {
	return ""
}

func TestIsolate(t *testing.T) {
	tests := []struct {
		name  string
		prog  ProgramBlock
		steps []testStep
	}{
		{
			name: "basic steps",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
				Sync(func(ctx Context) { ctx.SetVar("y", 2) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"x": 1, "y": 2},
				},
			},
		},
		{
			name: "branch taken",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("flag", true) }),
				If(func(ctx Context) bool { return ctx.GetVar("flag").(bool) }, Body(
					Sync(func(ctx Context) { ctx.SetVar("result", "yes") }),
				), Body(
					Sync(func(ctx Context) { ctx.SetVar("result", "no") }),
				)),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 2, wantEvents: 0},
				{
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"result": "yes"},
				},
				{wantDone: true, wantPC: 5, wantEvents: 0},
			},
		},
		{
			name: "branch not taken",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("flag", false) }),
				If(func(ctx Context) bool { return ctx.GetVar("flag").(bool) }, Body(
					Sync(func(ctx Context) { ctx.SetVar("result", "yes") }),
				), Body(
					Sync(func(ctx Context) { ctx.SetVar("result", "no") }),
				)),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 4, wantEvents: 0},
				{
					wantDone:   true,
					wantPC:     5,
					wantEvents: 0,
					wantVars:   map[string]any{"result": "no"},
				},
			},
		},
		{
			name: "jump forward",
			prog: Program(Body(
				Goto("end"),
				Sync(func(ctx Context) { ctx.SetVar("skipped", true) }),
				BodyLabeled("end",
					Sync(func(ctx Context) { ctx.SetVar("done", true) }),
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 2, wantEvents: 0},
				{
					wantDone:   true,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"done": true},
				},
			},
		},
		{
			name: "jump backward",
			prog: Program(Body(
				BodyLabeled("loop",
					Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
					Goto("loop"),
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 0, wantEvents: 0},
				{
					wantDone:   false,
					wantPC:     1,
					wantEvents: 0,
					wantVars:   map[string]any{"x": 1},
				},
			},
		},
		{
			name: "exit",
			prog: Program(Body(
				Ret(func(ctx Context) { ctx.SetVar("__return__", 42) }),
				Sync(func(ctx Context) { ctx.SetVar("unreachable", true) }),
			)),
			steps: []testStep{
				{
					wantDone:   false,
					wantPC:     1,
					wantEvents: 0,
					wantVars:   map[string]any{"__return__": 42},
				},
				{wantDone: false, wantPC: 2, wantEvents: 0},
				{
					wantDone: true,
					wantPC:   3,
				},
			},
		},
		{
			name: "sleep and notify",
			prog: Program(Body(
				Sleep(func(ctx Context) string { return "1s" }),
				Sync(func(ctx Context) { ctx.SetVar("done", true) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "1s"},
					},
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"done": true},
				},
			},
		},
		{
			name: "await with notify",
			prog: Program(Body(
				Await(
					func(ctx Context) (Event, error) {
						return TimerEvent{expire: "2s"}, nil
					},
					func(ctx Context, event Event) error {
						ctx.SetVar("triggered", true)
						return nil
					},
				),
				Sync(func(ctx Context) { ctx.SetVar("done", true) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "2s"},
					},
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"triggered": true, "done": true},
				},
			},
		},
		{
			name: "notify when not awaiting",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
			)),
			steps: []testStep{
				{wantDone: true, wantPC: 1, wantEvents: 0},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "1s"},
					},
					wantErr:    true,
					wantErrMsg: "isolate error: notified an Isolate that is done",
				},
			},
		},
		{
			name: "notify when done",
			prog: Program(Body()),
			steps: []testStep{
				{wantDone: true, wantPC: 0},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "1s"},
					},
					wantErr:    true,
					wantErrMsg: "isolate error: notified an Isolate that is done",
				},
			},
		},
		{
			name: "await error",
			prog: Program(Body(
				Await(
					func(ctx Context) (Event, error) {
						return nil, fmt.Errorf("start failed")
					},
					func(ctx Context, event Event) error {
						return nil
					},
				),
			)),
			steps: []testStep{
				{
					wantErr:    true,
					wantErrMsg: "isolate error: Isolate unable to await: start failed",
				},
			},
		},
		{
			name: "trigger error",
			prog: Program(Body(
				Await(
					func(ctx Context) (Event, error) {
						return TimerEvent{expire: "1s"}, nil
					},
					func(ctx Context, event Event) error {
						return fmt.Errorf("trigger failed")
					},
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "1s"},
					},
					wantErr:    true,
					wantErrMsg: "isolate error: Isolate unable to resolve notify: trigger failed",
				},
			},
		},
		{
			name: "complex workflow with sleep and goto",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("counter", 0) }),
				BodyLabeled("loop",
					Sleep(func(ctx Context) string { return "100ms" }),
					Sync(func(ctx Context) {
						ctx.SetVar("counter", ctx.GetVar("counter").(int)+1)
					}),
					Goto("loop"),
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "100ms"},
					},
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"counter": 1},
				},
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify: &NotifyIsolate{
						idx:   0,
						event: TimerEvent{expire: "100ms"},
					},
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"counter": 2},
				},
			},
		},
	}

	runInterpreterTests(t, tests)
}

type testStep struct {
	notify     *NotifyIsolate
	wantDone   bool
	wantPC     int
	wantEvents int
	wantErr    bool
	wantErrMsg string
	wantVars   map[string]any
}

func runInterpreterTests(
	t *testing.T,
	tests []struct {
		name  string
		prog  ProgramBlock
		steps []testStep
	},
) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &testContext{}
			instr := Compile(tt.prog)
			iso := NewIsolate(ctx, instr)

			for i, step := range tt.steps {
				done, events, err := iso.Run(step.notify)

				if step.wantErr {
					if err == nil {
						t.Fatalf("step %d: expected error, got nil", i)
					}
					if step.wantErrMsg != "" && err.Error() != step.wantErrMsg {
						t.Errorf(
							"step %d: error mismatch: got %q, want %q",
							i,
							err.Error(),
							step.wantErrMsg,
						)
					}
					return
				}

				if err != nil {
					t.Fatalf("step %d: unexpected error: %v", i, err)
				}

				if done != step.wantDone {
					t.Errorf(
						"step %d: done mismatch: got %v, want %v",
						i,
						done,
						step.wantDone,
					)
				}

				if iso.pc != step.wantPC {
					t.Errorf(
						"step %d: pc mismatch: got %d, want %d",
						i,
						iso.pc,
						step.wantPC,
					)
				}

				if len(events) != step.wantEvents {
					t.Errorf(
						"step %d: events count mismatch: got %d, want %d",
						i,
						len(events),
						step.wantEvents,
					)
				}

				if step.wantVars != nil {
					for key, want := range step.wantVars {
						got := ctx.GetVar(key)
						if got != want {
							t.Errorf(
								"step %d: var %s mismatch: got %v, want %v",
								i,
								key,
								got,
								want,
							)
						}
					}
				}
			}
		})
	}
}
