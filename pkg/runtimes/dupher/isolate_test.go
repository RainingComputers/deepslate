package runtime_test

import (
	"fmt"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/platforms"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
)

func TestIsolate(t *testing.T) {
	tests := []isolateTestCase{
		{
			name: "basic steps",
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) { ctx.SetVar("x", 1) }),
				runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("y", 2) }),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) { ctx.SetVar("flag", true) }),
				runtime.If(
					2,
					func(ctx runtime.Context) bool {
						return runtime.GetVar[bool](ctx, "flag")
					},
					runtime.Body(3,
						runtime.Sync(
							4,
							func(ctx runtime.Context) { ctx.SetVar("result", "yes") },
						),
					),
					runtime.Body(5,
						runtime.Sync(
							6,
							func(ctx runtime.Context) { ctx.SetVar("result", "no") },
						),
					),
				),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) { ctx.SetVar("flag", false) }),
				runtime.If(
					2,
					func(ctx runtime.Context) bool {
						return platforms.GetVar[bool](ctx, "flag")
					},
					runtime.Body(3,
						runtime.Sync(
							4,
							func(ctx runtime.Context) { ctx.SetVar("result", "yes") },
						),
					),
					runtime.Body(5,
						runtime.Sync(
							6,
							func(ctx runtime.Context) { ctx.SetVar("result", "no") },
						),
					),
				),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Goto(1, "end"),
				runtime.Sync(
					2,
					func(ctx runtime.Context) { ctx.SetVar("skipped", true) },
				),
				runtime.BodyLabeled(
					3, "end",
					runtime.Sync(
						4,
						func(ctx runtime.Context) { ctx.SetVar("done", true) },
					),
				),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(1, "loop",
					runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("x", 1) }),
					runtime.Goto(3, "loop"),
				),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Ret(
					1,
					func(ctx runtime.Context) { ctx.SetVar("__return__", 42) },
				),
				runtime.Sync(
					2,
					func(ctx runtime.Context) { ctx.SetVar("unreachable", true) },
				),
			), "", ""),
			steps: []isolateTestStep{
				{
					wantDone:   false,
					wantPC:     1,
					wantEvents: 0,
					wantVars:   map[string]any{"__return__": 42},
				},
				{
					wantDone: true,
					wantPC:   3,
				},
			},
		},
		{
			name: "await with notify",
			prog: runtime.Program(runtime.Body(0,
				runtime.Await(
					1,
					func(ctx runtime.Context) (platforms.Event, error) {
						return platforms.TimerEvent{Id: "timer1", Expire: 2000}, nil
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						ctx.SetVar("triggered", true)
						return nil
					},
				),
				runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("done", true) }),
			), "", ""),
			steps: []isolateTestStep{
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
			name: "await all first future fires",
			prog: runtime.Program(runtime.Body(0,
				runtime.AwaitAll(1,
					runtime.NewFuture(
						func(ctx runtime.Context) (platforms.Event, error) {
							return platforms.HttpListenEvent{
								Method: "POST", Url: "/listen",
							}, nil
						},
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							n, ok := notify.(platforms.HttpListenEventNotify)
							if ok {
								ctx.SetVar("result", string(n.Response))
							}
							return nil
						},
					),
					runtime.NewFuture(
						func(ctx runtime.Context) (platforms.Event, error) {
							return platforms.TimerEvent{
								Id: "listen-timeout", Expire: 5000,
							}, nil
						},
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							ctx.SetVar("result", "timeout")
							return nil
						},
					),
				),
				runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("after", true) }),
			), "", ""),
			steps: []isolateTestStep{
				{wantDone: false, wantPC: 0, wantEvents: 2},
				{
					notify: platforms.HttpListenEventNotify{
						Targ: 0, Idx: 0, Response: []byte("hello"),
					},
					wantDone:   true,
					wantPC:     2,
					wantEvents: 0,
					wantVars:   map[string]any{"result": "hello", "after": true},
				},
			},
		},
		{
			name: "await all second future fires zero residue",
			prog: runtime.Program(runtime.Body(0,
				runtime.AwaitAll(1,
					runtime.NewFuture(
						func(ctx runtime.Context) (platforms.Event, error) {
							return platforms.HttpListenEvent{
								Method: "POST", Url: "/listen",
							}, nil
						},
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							n, ok := notify.(platforms.HttpListenEventNotify)
							if ok {
								ctx.SetVar("result", string(n.Response))
							}
							return nil
						},
					),
					runtime.NewFuture(
						func(ctx runtime.Context) (platforms.Event, error) {
							return platforms.TimerEvent{
								Id: "listen-timeout", Expire: 5000,
							}, nil
						},
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							_, ok := notify.(platforms.TimerEventNotify)
							if ok {
								ctx.SetVar("result", "timeout")
							}
							return nil
						},
					),
				),
				runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("after", true) }),
			), "", ""),
			steps: []isolateTestStep{
				{wantDone: false, wantPC: 0, wantEvents: 2},
				{
					notify: platforms.TimerEventNotify{
						Targ: 0, Idx: 1,
					},
					wantDone:   true,
					wantPC:     2,
					wantEvents: 0,
					wantVars:   map[string]any{"result": "timeout", "after": true},
				},
			},
		},
		{
			name: "call does not advance pc",
			prog: runtime.Program(runtime.Body(0,
				runtime.Call(
					1,
					"Callee",
					"Callee",
					func(ctx runtime.Context) map[string]any {
						return map[string]any{"a": 1}
					},
					[]func(runtime.Context, runtime.Context){
						func(ctx runtime.Context, calleeCtx runtime.Context) {
							ctx.SetVar("returned", true)
						},
					},
				),
				runtime.Sync(2, func(ctx runtime.Context) { ctx.SetVar("after", true) }),
			), "", ""),
			steps: []isolateTestStep{
				{wantDone: false, wantPC: 0, wantEvents: 0, wantEnter: true},
				{wantDone: false, wantPC: 0, wantEvents: 0, wantEnter: true},
			},
		},
		{
			name: "notify when not awaiting",
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) { ctx.SetVar("x", 1) }),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Await(
					1,
					func(ctx runtime.Context) (platforms.Event, error) {
						return nil, fmt.Errorf("start failed")
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						return nil
					},
				),
			), "", ""),
			steps: []isolateTestStep{
				{
					wantErr:    true,
					wantErrMsg: "isolate error: unable to await: start failed",
				},
			},
		},
		{
			name: "trigger error",
			prog: runtime.Program(runtime.Body(0,
				runtime.Await(
					1,
					func(ctx runtime.Context) (platforms.Event, error) {
						return platforms.TimerEvent{Id: "timer2", Expire: 1000}, nil
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						return fmt.Errorf("trigger failed")
					},
				),
			), "", ""),
			steps: []isolateTestStep{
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
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(
					1,
					func(ctx runtime.Context) { ctx.SetVar("counter", 0) },
				),
				runtime.BodyLabeled(
					2, "loop",
					runtime.Await(
						3,
						func(ctx runtime.Context) (platforms.Event, error) {
							return platforms.TimerEvent{
								Id: "test-timer", Expire: 100,
							}, nil
						},
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							return nil
						},
					),
					runtime.Sync(4, func(ctx runtime.Context) {
						ctx.SetVar("counter", runtime.GetVar[int](ctx, "counter")+1)
					}),
					runtime.Goto(5, "loop"),
				),
			), "", ""),
			steps: []isolateTestStep{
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
