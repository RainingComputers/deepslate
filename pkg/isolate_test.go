package deepslate_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func TestIsolate(t *testing.T) {
	tests := []isolateTestCase{
		{
			name: "basic steps",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("x", 1) }),
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("y", 2) }),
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("flag", true) }),
				deepslate.If(
					func(ctx deepslate.Context) bool {
						return deepslate.GetVar[bool](ctx, "flag")
					},
					deepslate.Body(
						deepslate.Sync(
							func(ctx deepslate.Context) { ctx.SetVar("result", "yes") },
						),
					),
					deepslate.Body(
						deepslate.Sync(
							func(ctx deepslate.Context) { ctx.SetVar("result", "no") },
						),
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("flag", false) }),
				deepslate.If(
					func(ctx deepslate.Context) bool {
						return platforms.GetVar[bool](ctx, "flag")
					},
					deepslate.Body(
						deepslate.Sync(
							func(ctx deepslate.Context) { ctx.SetVar("result", "yes") },
						),
					),
					deepslate.Body(
						deepslate.Sync(
							func(ctx deepslate.Context) { ctx.SetVar("result", "no") },
						),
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.Goto("end"),
				deepslate.Sync(
					func(ctx deepslate.Context) { ctx.SetVar("skipped", true) },
				),
				deepslate.BodyLabeled(
					"end",
					deepslate.Sync(
						func(ctx deepslate.Context) { ctx.SetVar("done", true) },
					),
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.BodyLabeled("loop",
					deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("x", 1) }),
					deepslate.Goto("loop"),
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.Ret(
					func(ctx deepslate.Context) { ctx.SetVar("__return__", 42) },
				),
				deepslate.Sync(
					func(ctx deepslate.Context) { ctx.SetVar("unreachable", true) },
				),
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
			name: "await with notify",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Await(
					func(ctx deepslate.Context) (platforms.Event, error) {
						return platforms.TimerEvent{Id: "timer1", Expire: 2000}, nil
					},
					func(ctx deepslate.Context, notify platforms.EventNotify) error {
						ctx.SetVar("triggered", true)
						return nil
					},
				),
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("done", true) }),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify:   platforms.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone: true,
					wantPC:   2,
					wantVars: map[string]any{"triggered": true, "done": true},
				},
			},
		},
		{
			name: "notify when not awaiting",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(func(ctx deepslate.Context) { ctx.SetVar("x", 1) }),
			)),
			steps: []testStep{
				{wantDone: true, wantPC: 1, wantEvents: 0},
				{
					notify:     platforms.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: isolate is done",
				},
			},
		},
		{
			name: "notify when done",
			prog: deepslate.Program(deepslate.Body()),
			steps: []testStep{
				{wantDone: true, wantPC: 0},
				{
					notify:     platforms.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: isolate is done",
				},
			},
		},
		{
			name: "await error",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Await(
					func(ctx deepslate.Context) (platforms.Event, error) {
						return nil, fmt.Errorf("start failed")
					},
					func(ctx deepslate.Context, notify platforms.EventNotify) error {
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
			prog: deepslate.Program(deepslate.Body(
				deepslate.Await(
					func(ctx deepslate.Context) (platforms.Event, error) {
						return platforms.TimerEvent{Id: "timer2", Expire: 1000}, nil
					},
					func(ctx deepslate.Context, notify platforms.EventNotify) error {
						return fmt.Errorf("trigger failed")
					},
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 0, wantEvents: 1},
				{
					notify:     platforms.TimerEventNotify{Targ: 0, Idx: 0},
					wantErr:    true,
					wantErrMsg: "isolate error: unable to resolve notify: trigger failed",
				},
			},
		},
		{
			name: "complex workflow with sleep and goto",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(
					func(ctx deepslate.Context) { ctx.SetVar("counter", 0) },
				),
				deepslate.BodyLabeled(
					"loop",
					deepslate.Sleep(
						func(ctx deepslate.Context) time.Duration {
							return 100 * time.Millisecond
						},
					),
					deepslate.Sync(func(ctx deepslate.Context) {
						ctx.SetVar("counter", deepslate.GetVar[int](ctx, "counter")+1)
					}),
					deepslate.Goto("loop"),
				),
			)),
			steps: []testStep{
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify:     platforms.TimerEventNotify{Targ: 0, Idx: 0},
					wantDone:   false,
					wantPC:     3,
					wantEvents: 0,
					wantVars:   map[string]any{"counter": 1},
				},
				{wantDone: false, wantPC: 1, wantEvents: 0},
				{wantDone: false, wantPC: 1, wantEvents: 1},
				{
					notify:     platforms.TimerEventNotify{Targ: 0, Idx: 0},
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
