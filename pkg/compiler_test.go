package dupher_test

import (
	"testing"

	"github.com/RainingComputers/dupher/pkg"
	"github.com/RainingComputers/dupher/pkg/platforms"
)

func TestCompiler(t *testing.T) {
	tests := []compilerTestCase{
		{
			name:       "empty program",
			prog:       dupher.Program(dupher.Body()),
			wantInstrs: []dupher.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: dupher.Program(dupher.Body(
				dupher.Sync(func(ctx platforms.Context) {}),
				dupher.Sync(func(ctx platforms.Context) {}),
				dupher.Sync(func(ctx platforms.Context) {}),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
			},
		},
		{
			name: "ret block",
			prog: dupher.Program(dupher.Body(
				dupher.Ret(func(ctx platforms.Context) {}),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Exit{},
			},
		},
		{
			name: "pass block",
			prog: dupher.Program(dupher.Body(
				dupher.Pass(),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Nop{},
			},
		},
		{
			name: "if block without else",
			prog: dupher.Program(dupher.Body(
				dupher.If(func(ctx platforms.Context) bool { return true }, dupher.Body(
					dupher.Sync(func(ctx platforms.Context) {}),
				), dupher.Body(dupher.Pass())),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   3,
				},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 4},
				dupher.Nop{},
			},
		},
		{
			name: "if block with else",
			prog: dupher.Program(dupher.Body(
				dupher.If(func(ctx platforms.Context) bool { return true }, dupher.Body(
					dupher.Sync(func(ctx platforms.Context) {}),
				), dupher.Body(
					dupher.Sync(func(ctx platforms.Context) {}),
				)),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   3,
				},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 4},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
			},
		},
		{
			name: "nested if blocks",
			prog: dupher.Program(dupher.Body(
				dupher.If(func(ctx platforms.Context) bool { return true }, dupher.Body(
					dupher.If(
						func(ctx platforms.Context) bool { return false },
						dupher.Body(
							dupher.Sync(func(ctx platforms.Context) {}),
						),
						dupher.Body(
							dupher.Sync(func(ctx platforms.Context) {}),
						),
					),
				), dupher.Body(dupher.Pass())),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   6,
				},
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return false },
					No:   4,
				},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 5},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 7},
				dupher.Nop{},
			},
		},
		{
			name: "await block",
			prog: dupher.Program(dupher.Body(
				dupher.Await(
					func(ctx platforms.Context) (platforms.Event, error) { return nil, nil },
					func(ctx platforms.Context, notify platforms.EventNotify) error { return nil },
				),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Select{
					Start: []dupher.StartFunc{
						func(ctx platforms.Context) (platforms.Event, error) { return nil, nil },
					},
					Trigger: []dupher.TriggerFunc{
						func(ctx platforms.Context, notify platforms.EventNotify) error { return nil },
					},
				},
			},
		},
		{
			name: "labeled block with goto",
			prog: dupher.Program(dupher.Body(
				dupher.BodyLabeled("loop",
					dupher.Sync(func(ctx platforms.Context) {}),
					dupher.Goto("loop"),
				),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: dupher.Program(dupher.Body(
				dupher.Goto("end"),
				dupher.Sync(func(ctx platforms.Context) {}),
				dupher.BodyLabeled("end",
					dupher.Sync(func(ctx platforms.Context) {}),
				),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Jump{Loc: 2},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
			},
		},
		{
			name: "multiple labels",
			prog: dupher.Program(dupher.Body(
				dupher.BodyLabeled("start",
					dupher.Sync(func(ctx platforms.Context) {}),
				),
				dupher.BodyLabeled("middle",
					dupher.Sync(func(ctx platforms.Context) {}),
				),
				dupher.BodyLabeled("end",
					dupher.Sync(func(ctx platforms.Context) {}),
				),
				dupher.Goto("start"),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 0},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: dupher.Program(dupher.Body(
				dupher.BodyLabeled("start",
					dupher.Sync(func(ctx platforms.Context) {}),
				),
				dupher.If(
					func(ctx platforms.Context) bool { return true },
					dupher.Body(
						dupher.If(
							func(ctx platforms.Context) bool { return true },
							dupher.Body(
								dupher.Sync(func(ctx platforms.Context) {}),
								dupher.Goto("increment"),
							),
							dupher.Body(
								dupher.If(
									func(ctx platforms.Context) bool { return true },
									dupher.Body(
										dupher.Sync(
											func(ctx platforms.Context) {},
										),
										dupher.Goto("increment"),
									),
									dupher.Body(
										dupher.Sync(
											func(ctx platforms.Context) {},
										),
										dupher.Goto("increment"),
									),
								),
							),
						),
					),
					dupher.Body(
						dupher.Goto("end"),
					),
				),
				dupher.BodyLabeled(
					"increment",
					dupher.Sync(
						func(ctx platforms.Context) {},
					),
					dupher.Goto("start"),
				),
				dupher.BodyLabeled(
					"end",
					dupher.Ret(
						func(ctx platforms.Context) {},
					),
				),
			)),
			wantInstrs: []dupher.Instruction{
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   13,
				},
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   6,
				},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 14},
				dupher.Jump{Loc: 12},
				dupher.Branch{
					Pred: func(ctx platforms.Context) bool { return true },
					No:   10,
				},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 14},
				dupher.Jump{Loc: 12},
				dupher.Step{Stmt: func(ctx platforms.Context) {}},
				dupher.Jump{Loc: 14},
				dupher.Jump{Loc: 14},
				dupher.Jump{Loc: 16},
				dupher.Step{
					Stmt: func(ctx platforms.Context) {},
				},
				dupher.Jump{Loc: 0},
				dupher.Step{
					Stmt: func(ctx platforms.Context) {},
				},
				dupher.Exit{},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
