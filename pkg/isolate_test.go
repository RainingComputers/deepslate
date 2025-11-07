package dupher_test

import (
	"fmt"
	"testing"
	"time"

	du "github.com/RainingComputers/dupher/pkg"
)

func TestIsolate(t *testing.T) {
	tests := []isolateTestCase{
		{
			name: "basic steps",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
				du.Sync(func(ctx du.Context) { ctx.SetVar("y", 2) }),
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
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("flag", true) }),
				du.If(
					func(ctx du.Context) bool { return ctx.GetVar("flag").(bool) },
					du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("result", "yes") }),
					),
					du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("result", "no") }),
					),
				),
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
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("flag", false) }),
				du.If(
					func(ctx du.Context) bool { return ctx.GetVar("flag").(bool) },
					du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("result", "yes") }),
					),
					du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("result", "no") }),
					),
				),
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
			prog: du.Program(du.Body(
				du.Goto("end"),
				du.Sync(func(ctx du.Context) { ctx.SetVar("skipped", true) }),
				du.BodyLabeled("end",
					du.Sync(func(ctx du.Context) { ctx.SetVar("done", true) }),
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
			prog: du.Program(du.Body(
				du.BodyLabeled("loop",
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
					du.Goto("loop"),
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
			prog: du.Program(du.Body(
				du.Ret(func(ctx du.Context) { ctx.SetVar("__return__", 42) }),
				du.Sync(func(ctx du.Context) { ctx.SetVar("unreachable", true) }),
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
			prog: du.Program(du.Body(
				du.Sleep(func(ctx du.Context) time.Duration { return time.Second }),
				du.Sync(func(ctx du.Context) { ctx.SetVar("done", true) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify:   du.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"done": true},
				},
			},
		},
		{
			name: "await with notify",
			prog: du.Program(du.Body(
				du.Await(
					func(ctx du.Context) (du.Event, error) {
						return du.TimerEvent{Id: "timer1", Expire: 2000}, nil
					},
					func(ctx du.Context, notify du.EventNotify) error {
						ctx.SetVar("triggered", true)
						return nil
					},
				),
				du.Sync(func(ctx du.Context) { ctx.SetVar("done", true) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify:   du.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"triggered": true, "done": true},
				},
			},
		},
		{
			name: "notify when not awaiting",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
			)),
			steps: []testStep{
				{wantDone: true, wantPC: 1, wantEvents: 0},
				{
					notify:     du.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: isolate is done",
				},
			},
		},
		{
			name: "notify when done",
			prog: du.Program(du.Body()),
			steps: []testStep{
				{wantDone: true, wantPC: 0},
				{
					notify:     du.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: isolate is done",
				},
			},
		},
		{
			name: "await error",
			prog: du.Program(du.Body(
				du.Await(
					func(ctx du.Context) (du.Event, error) {
						return nil, fmt.Errorf("start failed")
					},
					func(ctx du.Context, notify du.EventNotify) error {
						return nil
					},
				),
			)),
			steps: []testStep{
				{
					wantErr:    true,
					wantErrMsg: "isolate error: unable to await: start failed",
				},
			},
		},
		{
			name: "trigger error",
			prog: du.Program(du.Body(
				du.Await(
					func(ctx du.Context) (du.Event, error) {
						return du.TimerEvent{Id: "timer2", Expire: 1000}, nil
					},
					func(ctx du.Context, notify du.EventNotify) error {
						return fmt.Errorf("trigger failed")
					},
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify:     du.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: unable to resolve notify: trigger failed",
				},
			},
		},
		{
			name: "complex workflow with sleep and goto",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("counter", 0) }),
				du.BodyLabeled(
					"loop",
					du.Sleep(
						func(ctx du.Context) time.Duration { return 100 * time.Millisecond },
					),
					du.Sync(func(ctx du.Context) {
						ctx.SetVar("counter", ctx.GetVar("counter").(int)+1)
					}),
					du.Goto("loop"),
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify:     du.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"counter": 1},
				},
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify:     du.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"counter": 2},
				},
			},
		},
	}

	runTestTable(t, tests, runIsolateTest)
}
