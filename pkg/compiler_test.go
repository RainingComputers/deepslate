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
			name: "single sync block",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", 42) }),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 42) }},
			},
		},
		{
			name: "multiple sync blocks",
			prog: du.Program(du.Body(
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", 42) }),
				du.Sync(func(ctx du.Context) { ctx.SetVar("y", 10) }),
				du.Sync(func(ctx du.Context) { ctx.SetVar("z", 5) }),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 42) }},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("y", 10) }},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("z", 5) }},
			},
		},
		{
			name: "ret block",
			prog: du.Program(du.Body(
				du.Ret(func(ctx du.Context) { ctx.SetVar("__return__", 42) }),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("__return__", 42) }},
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
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
				), du.Body(du.Pass())),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 3},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Jump{Loc: 4},
				du.Nop{},
			},
		},
		{
			name: "if block with else",
			prog: du.Program(du.Body(
				du.If(func(ctx du.Context) bool { return true }, du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
				), du.Body(
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 2) }),
				)),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 3},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Jump{Loc: 4},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 2) }},
			},
		},
		{
			name: "nested if blocks",
			prog: du.Program(du.Body(
				du.If(func(ctx du.Context) bool { return true }, du.Body(
					du.If(func(ctx du.Context) bool { return false }, du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
					), du.Body(
						du.Sync(func(ctx du.Context) { ctx.SetVar("x", 2) }),
					)),
				), du.Body(du.Pass())),
			)),
			wantInstrs: []du.Instruction{
				du.Branch{Pred: func(ctx du.Context) bool { return true }, No: 6},
				du.Branch{Pred: func(ctx du.Context) bool { return false }, No: 4},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Jump{Loc: 5},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 2) }},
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
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
					du.Goto("loop"),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: du.Program(du.Body(
				du.Goto("end"),
				du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
				du.BodyLabeled("end",
					du.Sync(func(ctx du.Context) { ctx.SetVar("y", 2) }),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Jump{Loc: 2},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("y", 2) }},
			},
		},
		{
			name: "multiple labels",
			prog: du.Program(du.Body(
				du.BodyLabeled("start",
					du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
				),
				du.BodyLabeled("middle",
					du.Sync(func(ctx du.Context) { ctx.SetVar("y", 2) }),
				),
				du.BodyLabeled("end",
					du.Sync(func(ctx du.Context) { ctx.SetVar("z", 3) }),
				),
				du.Goto("start"),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("y", 2) }},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("z", 3) }},
				du.Jump{Loc: 0},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: du.Program(du.Body(
				du.BodyLabeled("start",
					du.Sync(func(ctx du.Context) { ctx.SetVar("counter", 0) }),
				),
				du.If(
					func(ctx du.Context) bool { return ctx.GetVar("counter").(int) < 3 },
					du.Body(
						du.If(
							func(ctx du.Context) bool { return ctx.GetVar("counter").(int) == 0 },
							du.Body(
								du.Sync(func(ctx du.Context) { ctx.SetVar("x", 1) }),
								du.Goto("increment"),
							),
							du.Body(
								du.If(
									func(ctx du.Context) bool { return ctx.GetVar("counter").(int) == 1 },
									du.Body(
										du.Sync(
											func(ctx du.Context) { ctx.SetVar("x", 2) },
										),
										du.Goto("increment"),
									),
									du.Body(
										du.Sync(
											func(ctx du.Context) { ctx.SetVar("x", 3) },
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
						func(ctx du.Context) { ctx.SetVar("counter", ctx.GetVar("counter").(int)+1) },
					),
					du.Goto("start"),
				),
				du.BodyLabeled(
					"end",
					du.Ret(
						func(ctx du.Context) { ctx.SetVar("__return__", ctx.GetVar("x")) },
					),
				),
			)),
			wantInstrs: []du.Instruction{
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("counter", 0) }},
				du.Branch{
					Pred: func(ctx du.Context) bool { return ctx.GetVar("counter").(int) < 3 },
					No:   13,
				},
				du.Branch{
					Pred: func(ctx du.Context) bool { return ctx.GetVar("counter").(int) == 0 },
					No:   6,
				},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 1) }},
				du.Jump{Loc: 14},
				du.Jump{Loc: 12},
				du.Branch{
					Pred: func(ctx du.Context) bool { return ctx.GetVar("counter").(int) == 1 },
					No:   10,
				},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 2) }},
				du.Jump{Loc: 14},
				du.Jump{Loc: 12},
				du.Step{Stmt: func(ctx du.Context) { ctx.SetVar("x", 3) }},
				du.Jump{Loc: 14},
				du.Jump{Loc: 14},
				du.Jump{Loc: 16},
				du.Step{
					Stmt: func(ctx du.Context) { ctx.SetVar("counter", ctx.GetVar("counter").(int)+1) },
				},
				du.Jump{Loc: 0},
				du.Step{
					Stmt: func(ctx du.Context) { ctx.SetVar("__return__", ctx.GetVar("x")) },
				},
				du.Exit{},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
