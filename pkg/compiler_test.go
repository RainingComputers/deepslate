package deepslate_test

import (
	"testing"

	"github.com/RainingComputers/deepslate/pkg"
	"github.com/RainingComputers/deepslate/pkg/platforms"
)

func TestCompiler(t *testing.T) {
	tests := []compilerTestCase{
		{
			name:       "empty program",
			prog:       deepslate.Program(deepslate.Body()),
			wantInstrs: []deepslate.Instruction{},
		},
		{
			name: "multiple sync blocks",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Sync(func(ctx deepslate.Context) {}),
				deepslate.Sync(func(ctx deepslate.Context) {}),
				deepslate.Sync(func(ctx deepslate.Context) {}),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
			},
		},
		{
			name: "ret block",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Ret(func(ctx deepslate.Context) {}),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Exit{},
			},
		},
		{
			name: "pass block",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Pass(),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Nop{},
			},
		},
		{
			name: "if block without else",
			prog: deepslate.Program(deepslate.Body(
				deepslate.If(
					func(ctx deepslate.Context) bool { return true },
					deepslate.Body(
						deepslate.Sync(func(ctx deepslate.Context) {}),
					),
					deepslate.Body(deepslate.Pass()),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   3,
				},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 4},
				deepslate.Nop{},
			},
		},
		{
			name: "if block with else",
			prog: deepslate.Program(deepslate.Body(
				deepslate.If(
					func(ctx deepslate.Context) bool { return true },
					deepslate.Body(
						deepslate.Sync(func(ctx deepslate.Context) {}),
					),
					deepslate.Body(
						deepslate.Sync(func(ctx deepslate.Context) {}),
					),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   3,
				},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 4},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
			},
		},
		{
			name: "nested if blocks",
			prog: deepslate.Program(deepslate.Body(
				deepslate.If(
					func(ctx deepslate.Context) bool { return true },
					deepslate.Body(
						deepslate.If(
							func(ctx deepslate.Context) bool { return false },
							deepslate.Body(
								deepslate.Sync(func(ctx deepslate.Context) {}),
							),
							deepslate.Body(
								deepslate.Sync(func(ctx deepslate.Context) {}),
							),
						),
					),
					deepslate.Body(deepslate.Pass()),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   6,
				},
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return false },
					No:   4,
				},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 5},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 7},
				deepslate.Nop{},
			},
		},
		{
			name: "await block",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Await(
					func(ctx deepslate.Context) (platforms.Event, error) {
						return nil, nil
					},
					func(ctx deepslate.Context, notify platforms.EventNotify) error {
						return nil
					},
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Select{
					Start: []deepslate.StartFunc{
						func(ctx deepslate.Context) (platforms.Event, error) {
							return nil, nil
						},
					},
					Trigger: []deepslate.TriggerFunc{
						func(ctx deepslate.Context, notify platforms.EventNotify) error {
							return nil
						},
					},
				},
			},
		},
		{
			name: "labeled block with goto",
			prog: deepslate.Program(deepslate.Body(
				deepslate.BodyLabeled("loop",
					deepslate.Sync(func(ctx deepslate.Context) {}),
					deepslate.Goto("loop"),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: deepslate.Program(deepslate.Body(
				deepslate.Goto("end"),
				deepslate.Sync(func(ctx deepslate.Context) {}),
				deepslate.BodyLabeled("end",
					deepslate.Sync(func(ctx deepslate.Context) {}),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Jump{Loc: 2},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
			},
		},
		{
			name: "multiple labels",
			prog: deepslate.Program(deepslate.Body(
				deepslate.BodyLabeled("start",
					deepslate.Sync(func(ctx deepslate.Context) {}),
				),
				deepslate.BodyLabeled("middle",
					deepslate.Sync(func(ctx deepslate.Context) {}),
				),
				deepslate.BodyLabeled("end",
					deepslate.Sync(func(ctx deepslate.Context) {}),
				),
				deepslate.Goto("start"),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 0},
			},
		},
		{
			name: "nested if with goto and labels",
			prog: deepslate.Program(deepslate.Body(
				deepslate.BodyLabeled("start",
					deepslate.Sync(func(ctx deepslate.Context) {}),
				),
				deepslate.If(
					func(ctx deepslate.Context) bool { return true },
					deepslate.Body(
						deepslate.If(
							func(ctx deepslate.Context) bool { return true },
							deepslate.Body(
								deepslate.Sync(func(ctx deepslate.Context) {}),
								deepslate.Goto("increment"),
							),
							deepslate.Body(
								deepslate.If(
									func(ctx deepslate.Context) bool { return true },
									deepslate.Body(
										deepslate.Sync(
											func(ctx deepslate.Context) {},
										),
										deepslate.Goto("increment"),
									),
									deepslate.Body(
										deepslate.Sync(
											func(ctx deepslate.Context) {},
										),
										deepslate.Goto("increment"),
									),
								),
							),
						),
					),
					deepslate.Body(
						deepslate.Goto("end"),
					),
				),
				deepslate.BodyLabeled(
					"increment",
					deepslate.Sync(
						func(ctx deepslate.Context) {},
					),
					deepslate.Goto("start"),
				),
				deepslate.BodyLabeled(
					"end",
					deepslate.Ret(
						func(ctx deepslate.Context) {},
					),
				),
			)),
			wantInstrs: []deepslate.Instruction{
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   13,
				},
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   6,
				},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 14},
				deepslate.Jump{Loc: 12},
				deepslate.Branch{
					Pred: func(ctx deepslate.Context) bool { return true },
					No:   10,
				},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 14},
				deepslate.Jump{Loc: 12},
				deepslate.Step{Stmt: func(ctx deepslate.Context) {}},
				deepslate.Jump{Loc: 14},
				deepslate.Jump{Loc: 14},
				deepslate.Jump{Loc: 16},
				deepslate.Step{
					Stmt: func(ctx deepslate.Context) {},
				},
				deepslate.Jump{Loc: 0},
				deepslate.Step{
					Stmt: func(ctx deepslate.Context) {},
				},
				deepslate.Exit{},
			},
		},
	}

	runTestTable(t, tests, runCompilerTest)
}
