package runtime_test

import (
	"testing"

	"github.com/RainingComputers/deepslate/pkg/platforms"
	runtime "github.com/RainingComputers/deepslate/pkg/runtimes/dupher"
)

func TestCompiler(t *testing.T) {
	tests := []compilerTestCase{
		{
			name:       "empty program",
			prog:       runtime.Program(runtime.Body(), ""),
			wantInstrs: []runtime.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: runtime.Program(runtime.Body(
				runtime.Sync(func(ctx runtime.Context) {}),
				runtime.Sync(func(ctx runtime.Context) {}),
				runtime.Sync(func(ctx runtime.Context) {}),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
			},
		},
		{
			name: "ret block",
			prog: runtime.Program(runtime.Body(
				runtime.Ret(func(ctx runtime.Context) {}),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Exit{},
			},
		},
		{
			name: "pass block",
			prog: runtime.Program(runtime.Body(
				runtime.Pass(),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Nop{},
			},
		},
		{
			name: "if block without else",
			prog: runtime.Program(runtime.Body(
				runtime.If(
					func(ctx runtime.Context) bool { return true },
					runtime.Body(
						runtime.Sync(func(ctx runtime.Context) {}),
					),
					runtime.Body(runtime.Pass()),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 4},
				runtime.Nop{},
			},
		},
		{
			name: "if block with else",
			prog: runtime.Program(runtime.Body(
				runtime.If(
					func(ctx runtime.Context) bool { return true },
					runtime.Body(
						runtime.Sync(func(ctx runtime.Context) {}),
					),
					runtime.Body(
						runtime.Sync(func(ctx runtime.Context) {}),
					),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 4},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
			},
		},
		{
			name: "nested if blocks",
			prog: runtime.Program(runtime.Body(
				runtime.If(
					func(ctx runtime.Context) bool { return true },
					runtime.Body(
						runtime.If(
							func(ctx runtime.Context) bool { return false },
							runtime.Body(
								runtime.Sync(func(ctx runtime.Context) {}),
							),
							runtime.Body(
								runtime.Sync(func(ctx runtime.Context) {}),
							),
						),
					),
					runtime.Body(runtime.Pass()),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return false },
					No:   4,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 5},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 7},
				runtime.Nop{},
			},
		},
		{
			name: "await block",
			prog: runtime.Program(runtime.Body(
				runtime.Await(
					func(ctx runtime.Context) (platforms.Event, error) {
						return nil, nil
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						return nil
					},
					0,
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Select{
					Line: 0,
					Start: []runtime.StartFunc{
						func(ctx runtime.Context) (platforms.Event, error) {
							return nil, nil
						},
					},
					Trigger: []runtime.TriggerFunc{
						func(ctx runtime.Context, notify platforms.EventNotify) error {
							return nil
						},
					},
				},
			},
		},
		{
			name: "labeled block with goto",
			prog: runtime.Program(runtime.Body(
				runtime.BodyLabeled("loop",
					runtime.Sync(func(ctx runtime.Context) {}),
					runtime.Goto("loop"),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: runtime.Program(runtime.Body(
				runtime.Goto("end"),
				runtime.Sync(func(ctx runtime.Context) {}),
				runtime.BodyLabeled("end",
					runtime.Sync(func(ctx runtime.Context) {}),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Jump{Loc: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
			},
		},
		{
			name: "multiple labels",
			prog: runtime.Program(runtime.Body(
				runtime.BodyLabeled("start",
					runtime.Sync(func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled("middle",
					runtime.Sync(func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled("end",
					runtime.Sync(func(ctx runtime.Context) {}),
				),
				runtime.Goto("start"),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 0},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: runtime.Program(runtime.Body(
				runtime.BodyLabeled("start",
					runtime.Sync(func(ctx runtime.Context) {}),
				),
				runtime.If(
					func(ctx runtime.Context) bool { return true },
					runtime.Body(
						runtime.If(
							func(ctx runtime.Context) bool { return true },
							runtime.Body(
								runtime.Sync(func(ctx runtime.Context) {}),
								runtime.Goto("increment"),
							),
							runtime.Body(
								runtime.If(
									func(ctx runtime.Context) bool { return true },
									runtime.Body(
										runtime.Sync(
											func(ctx runtime.Context) {},
										),
										runtime.Goto("increment"),
									),
									runtime.Body(
										runtime.Sync(
											func(ctx runtime.Context) {},
										),
										runtime.Goto("increment"),
									),
								),
							),
						),
					),
					runtime.Body(
						runtime.Goto("end"),
					),
				),
				runtime.BodyLabeled(
					"increment",
					runtime.Sync(
						func(ctx runtime.Context) {},
					),
					runtime.Goto("start"),
				),
				runtime.BodyLabeled(
					"end",
					runtime.Ret(
						func(ctx runtime.Context) {},
					),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   13,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 14},
				runtime.Jump{Loc: 12},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   10,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 14},
				runtime.Jump{Loc: 12},
				runtime.Step{Stmt: func(ctx runtime.Context) {}},
				runtime.Jump{Loc: 14},
				runtime.Jump{Loc: 14},
				runtime.Jump{Loc: 16},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
				},
				runtime.Jump{Loc: 0},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
				},
				runtime.Exit{},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
