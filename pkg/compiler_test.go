package dupher_test

import (
	"testing"

	du "github.com/RainingComputers/dupher/pkg"
)

func TestCompiler(t *testing.T) {
	tests := []compilerTestCase{
		{
			name:       "empty program",
			prog:       du.Program(du.Body()),
			wantInstrs: []du.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) {}),
				du.Sync(func(ctx du.Context) {}),
				du.Sync(func(ctx du.Context) {}),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Step{Stmt: func(ctx du.Context) {}},
			},
		},
		{
			name: "ret block",
			prog: du.Program(du.Body(
				du.Ret(func(ctx du.Context) {}),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Exit{},
			},
		},
		{
			name: "pass block",
			prog: du.Program(du.Body(
				du.Pass(),
			)),
			wantInstrs: []du.Instruction{
				du.Nop{},
			},
		},
		{
			name: "if block without else",
			prog: du.Program(du.Body(
				du.If(func(ctx du.Context) bool { return true }, du.Body(
					du.Sync(func(ctx du.Context) {}),
				), du.Body(du.Pass())),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 3},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 4},
				du.Nop{},
			},
		},
		{
			name: "if block with else",
			prog: du.Program(du.Body(
				du.If(func(ctx du.Context) bool { return true }, du.Body(
					du.Sync(func(ctx du.Context) {}),
				), du.Body(
					du.Sync(func(ctx du.Context) {}),
				)),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 3},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 4},
				du.Step{Stmt: func(ctx du.Context) {}},
			},
		},
		{
			name: "nested if blocks",
			prog: du.Program(du.Body(
				du.If(func(ctx du.Context) bool { return true }, du.Body(
					du.If(func(ctx du.Context) bool { return false }, du.Body(
						du.Sync(func(ctx du.Context) {}),
					), du.Body(
						du.Sync(func(ctx du.Context) {}),
					)),
				), du.Body(du.Pass())),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 6},
				du.Branch{Pred: func(ctx du.Context) bool { return false }, No: 4},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 5},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 7},
				du.Nop{},
			},
		},
		{
			name: "await block",
			prog: du.Program(du.Body(
				du.Await(
					func(ctx du.Context) (du.Event, error) { return nil, nil },
					func(ctx du.Context, notify du.EventNotify) error { return nil },
				),
			)),
			wantInstrs: []du.Instruction{
				du.Select{
					Start: []du.StartFunc{
						func(ctx du.Context) (du.Event, error) { return nil, nil },
					},
					Trigger: []du.TriggerFunc{
						func(ctx du.Context, notify du.EventNotify) error { return nil },
					},
				},
			},
		},
		{
			name: "labeled block with goto",
			prog: du.Program(du.Body(
				du.BodyLabeled("loop",
					du.Sync(func(ctx du.Context) {}),
					du.Goto("loop"),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: du.Program(du.Body(
				du.Goto("end"),
				du.Sync(func(ctx du.Context) {}),
				du.BodyLabeled("end",
					du.Sync(func(ctx du.Context) {}),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Jump{Loc: 2},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Step{Stmt: func(ctx du.Context) {}},
			},
		},
		{
			name: "multiple labels",
			prog: du.Program(du.Body(
				du.BodyLabeled("start",
					du.Sync(func(ctx du.Context) {}),
				),
				du.BodyLabeled("middle",
					du.Sync(func(ctx du.Context) {}),
				),
				du.BodyLabeled("end",
					du.Sync(func(ctx du.Context) {}),
				),
				du.Goto("start"),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 0},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: du.Program(du.Body(
				du.BodyLabeled("start",
					du.Sync(func(ctx du.Context) {}),
				),
				du.If(
					func(ctx du.Context) bool { return true },
					du.Body(
						du.If(
							func(ctx du.Context) bool { return true },
							du.Body(
								du.Sync(func(ctx du.Context) {}),
								du.Goto("increment"),
							),
							du.Body(
								du.If(
									func(ctx du.Context) bool { return true },
									du.Body(
										du.Sync(
											func(ctx du.Context) {},
										),
										du.Goto("increment"),
									),
									du.Body(
										du.Sync(
											func(ctx du.Context) {},
										),
										du.Goto("increment"),
									),
								),
							),
						),
					),
					du.Body(
						du.Goto("end"),
					),
				),
				du.BodyLabeled(
					"increment",
					du.Sync(
						func(ctx du.Context) {},
					),
					du.Goto("start"),
				),
				du.BodyLabeled(
					"end",
					du.Ret(
						func(ctx du.Context) {},
					),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Branch{
					Pred: func(ctx du.Context) bool { return true },
					No:   13,
				},
				du.Branch{
					Pred: func(ctx du.Context) bool { return true },
					No:   6,
				},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 14},
				du.Jump{Loc: 12},
				du.Branch{
					Pred: func(ctx du.Context) bool { return true },
					No:   10,
				},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 14},
				du.Jump{Loc: 12},
				du.Step{Stmt: func(ctx du.Context) {}},
				du.Jump{Loc: 14},
				du.Jump{Loc: 14},
				du.Jump{Loc: 16},
				du.Step{
					Stmt: func(ctx du.Context) {},
				},
				du.Jump{Loc: 0},
				du.Step{
					Stmt: func(ctx du.Context) {},
				},
				du.Exit{},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
