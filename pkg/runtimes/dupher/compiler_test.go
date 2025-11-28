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
			prog:       runtime.Program(runtime.Body(0), ""),
			wantInstrs: []runtime.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) {}),
				runtime.Sync(2, func(ctx runtime.Context) {}),
				runtime.Sync(3, func(ctx runtime.Context) {}),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 3},
			},
		},
		{
			name: "ret block",
			prog: runtime.Program(runtime.Body(0,
				runtime.Ret(1, func(ctx runtime.Context) {}),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Exit{Line: 1},
			},
		},
		{
			name: "pass block",
			prog: runtime.Program(runtime.Body(0,
				runtime.Pass(1),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Nop{Line: 1},
			},
		},
		{
			name: "if block without else",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					0,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(0,
						runtime.Sync(1, func(ctx runtime.Context) {}),
					),
					runtime.Body(0, runtime.Pass(0)),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
					Line: 0,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Jump{Loc: 4, Line: 0},
				runtime.Nop{Line: 0},
			},
		},
		{
			name: "if block with else",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					0,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(0,
						runtime.Sync(1, func(ctx runtime.Context) {}),
					),
					runtime.Body(0,
						runtime.Sync(2, func(ctx runtime.Context) {}),
					),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
					Line: 0,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Jump{Loc: 4, Line: 0},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
			},
		},
		{
			name: "nested if blocks",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					0,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(0,
						runtime.If(
							0,
							func(ctx runtime.Context) bool { return false },
							runtime.Body(0,
								runtime.Sync(1, func(ctx runtime.Context) {}),
							),
							runtime.Body(0,
								runtime.Sync(2, func(ctx runtime.Context) {}),
							),
						),
					),
					runtime.Body(0, runtime.Pass(0)),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
					Line: 0,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return false },
					No:   4,
					Line: 0,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Jump{Loc: 5, Line: 0},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Jump{Loc: 7, Line: 0},
				runtime.Nop{Line: 0},
			},
		},
		{
			name: "await block",
			prog: runtime.Program(runtime.Body(0,
				runtime.Await(
					5,
					func(ctx runtime.Context) (platforms.Event, error) {
						return nil, nil
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						return nil
					},
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Select{
					Line: 5,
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
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(0, "loop",
					runtime.Sync(1, func(ctx runtime.Context) {}),
					runtime.Goto(2, "loop"),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Jump{Loc: 0, Line: 2},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: runtime.Program(runtime.Body(0,
				runtime.Goto(1, "end"),
				runtime.Sync(2, func(ctx runtime.Context) {}),
				runtime.BodyLabeled(0, "end",
					runtime.Sync(3, func(ctx runtime.Context) {}),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Jump{Loc: 2, Line: 1},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 3},
			},
		},
		{
			name: "multiple labels",
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(0, "start",
					runtime.Sync(1, func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled(0, "middle",
					runtime.Sync(2, func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled(0, "end",
					runtime.Sync(3, func(ctx runtime.Context) {}),
				),
				runtime.Goto(4, "start"),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 3},
				runtime.Jump{Loc: 0, Line: 4},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(0, "start",
					runtime.Sync(1, func(ctx runtime.Context) {}),
				),
				runtime.If(
					0,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(0,
						runtime.If(
							0,
							func(ctx runtime.Context) bool { return true },
							runtime.Body(0,
								runtime.Sync(2, func(ctx runtime.Context) {}),
								runtime.Goto(3, "increment"),
							),
							runtime.Body(0,
								runtime.If(
									0,
									func(ctx runtime.Context) bool { return true },
									runtime.Body(0,
										runtime.Sync(
											4, func(ctx runtime.Context) {},
										),
										runtime.Goto(5, "increment"),
									),
									runtime.Body(0,
										runtime.Sync(
											6, func(ctx runtime.Context) {},
										),
										runtime.Goto(7, "increment"),
									),
								),
							),
						),
					),
					runtime.Body(0,
						runtime.Goto(8, "end"),
					),
				),
				runtime.BodyLabeled(
					0, "increment",
					runtime.Sync(
						9, func(ctx runtime.Context) {},
					),
					runtime.Goto(10, "start"),
				),
				runtime.BodyLabeled(
					0, "end",
					runtime.Ret(
						11, func(ctx runtime.Context) {},
					),
				),
			), ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   13,
					Line: 0,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
					Line: 0,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Jump{Loc: 14, Line: 3},
				runtime.Jump{Loc: 12, Line: 0},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   10,
					Line: 0,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 4},
				runtime.Jump{Loc: 14, Line: 5},
				runtime.Jump{Loc: 12, Line: 0},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 6},
				runtime.Jump{Loc: 14, Line: 7},
				runtime.Jump{Loc: 14, Line: 0},
				runtime.Jump{Loc: 16, Line: 8},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
					Line: 9,
				},
				runtime.Jump{Loc: 0, Line: 10},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
					Line: 11,
				},
				runtime.Exit{Line: 11},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
