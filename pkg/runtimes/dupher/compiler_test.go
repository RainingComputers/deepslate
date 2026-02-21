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
			prog:       runtime.Program(runtime.Body(0), "", ""),
			wantInstrs: []runtime.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: runtime.Program(runtime.Body(0,
				runtime.Sync(1, func(ctx runtime.Context) {}),
				runtime.Sync(2, func(ctx runtime.Context) {}),
				runtime.Sync(3, func(ctx runtime.Context) {}),
			), "", ""),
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
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 1},
				runtime.Exit{Line: 1},
			},
		},
		{
			name: "pass block",
			prog: runtime.Program(runtime.Body(0,
				runtime.Pass(1),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Nop{Line: 1},
			},
		},
		{
			name: "if block without else",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					1,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(2,
						runtime.Sync(3, func(ctx runtime.Context) {}),
					),
					runtime.Body(4, runtime.Pass(5)),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
					Line: 1,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 3},
				runtime.Jump{Loc: 4, Line: 1},
				runtime.Nop{Line: 5},
			},
		},
		{
			name: "if block with else",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					1,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(2,
						runtime.Sync(3, func(ctx runtime.Context) {}),
					),
					runtime.Body(4,
						runtime.Sync(5, func(ctx runtime.Context) {}),
					),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   3,
					Line: 1,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 3},
				runtime.Jump{Loc: 4, Line: 1},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 5},
			},
		},
		{
			name: "nested if blocks",
			prog: runtime.Program(runtime.Body(0,
				runtime.If(
					1,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(2,
						runtime.If(
							3,
							func(ctx runtime.Context) bool { return false },
							runtime.Body(4,
								runtime.Sync(5, func(ctx runtime.Context) {}),
							),
							runtime.Body(6,
								runtime.Sync(7, func(ctx runtime.Context) {}),
							),
						),
					),
					runtime.Body(8, runtime.Pass(9)),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
					Line: 1,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return false },
					No:   4,
					Line: 3,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 5},
				runtime.Jump{Loc: 5, Line: 3},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 7},
				runtime.Jump{Loc: 7, Line: 1},
				runtime.Nop{Line: 9},
			},
		},
		{
			name: "await block",
			prog: runtime.Program(runtime.Body(0,
				runtime.Await(
					1,
					func(ctx runtime.Context) (platforms.Event, error) {
						return nil, nil
					},
					func(ctx runtime.Context, notify platforms.EventNotify) error {
						return nil
					},
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Select{
					Line: 1,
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
				runtime.BodyLabeled(1, "loop",
					runtime.Sync(2, func(ctx runtime.Context) {}),
					runtime.Goto(3, "loop"),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Jump{Loc: 0, Line: 3},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: runtime.Program(runtime.Body(0,
				runtime.Goto(1, "end"),
				runtime.Sync(2, func(ctx runtime.Context) {}),
				runtime.BodyLabeled(3, "end",
					runtime.Sync(4, func(ctx runtime.Context) {}),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Jump{Loc: 2, Line: 1},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 4},
			},
		},
		{
			name: "multiple labels",
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(1, "start",
					runtime.Sync(2, func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled(3, "middle",
					runtime.Sync(4, func(ctx runtime.Context) {}),
				),
				runtime.BodyLabeled(5, "end",
					runtime.Sync(6, func(ctx runtime.Context) {}),
				),
				runtime.Goto(7, "start"),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 4},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 6},
				runtime.Jump{Loc: 0, Line: 7},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: runtime.Program(runtime.Body(0,
				runtime.BodyLabeled(1, "start",
					runtime.Sync(2, func(ctx runtime.Context) {}),
				),
				runtime.If(
					3,
					func(ctx runtime.Context) bool { return true },
					runtime.Body(4,
						runtime.If(
							5,
							func(ctx runtime.Context) bool { return true },
							runtime.Body(6,
								runtime.Sync(7, func(ctx runtime.Context) {}),
								runtime.Goto(8, "increment"),
							),
							runtime.Body(9,
								runtime.If(
									10,
									func(ctx runtime.Context) bool { return true },
									runtime.Body(11,
										runtime.Sync(
											12, func(ctx runtime.Context) {},
										),
										runtime.Goto(13, "increment"),
									),
									runtime.Body(14,
										runtime.Sync(
											15, func(ctx runtime.Context) {},
										),
										runtime.Goto(16, "increment"),
									),
								),
							),
						),
					),
					runtime.Body(17,
						runtime.Goto(18, "end"),
					),
				),
				runtime.BodyLabeled(
					19, "increment",
					runtime.Sync(
						20, func(ctx runtime.Context) {},
					),
					runtime.Goto(21, "start"),
				),
				runtime.BodyLabeled(
					22, "end",
					runtime.Ret(
						23, func(ctx runtime.Context) {},
					),
				),
			), "", ""),
			wantInstrs: []runtime.Instruction{
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 2},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   13,
					Line: 3,
				},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   6,
					Line: 5,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 7},
				runtime.Jump{Loc: 14, Line: 8},
				runtime.Jump{Loc: 12, Line: 5},
				runtime.Branch{
					Pred: func(ctx runtime.Context) bool { return true },
					No:   10,
					Line: 10,
				},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 12},
				runtime.Jump{Loc: 14, Line: 13},
				runtime.Jump{Loc: 12, Line: 10},
				runtime.Step{Stmt: func(ctx runtime.Context) {}, Line: 15},
				runtime.Jump{Loc: 14, Line: 16},
				runtime.Jump{Loc: 14, Line: 3},
				runtime.Jump{Loc: 16, Line: 18},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
					Line: 20,
				},
				runtime.Jump{Loc: 0, Line: 21},
				runtime.Step{
					Stmt: func(ctx runtime.Context) {},
					Line: 23,
				},
				runtime.Exit{Line: 23},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
