package dupher

import (
	"testing"
)

func TestCompiler(t *testing.T) {
	tests := []CompilerTestCase{
		{
			name:       "empty program",
			prog:       Program(Body()),
			wantInstrs: []Instruction{},
		},
		{
			name: "single sync block",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("x", 42) }),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 42) }},
			},
		},
		{
			name: "multiple sync blocks",
			prog: Program(Body(
				Sync(func(ctx Context) { ctx.SetVar("x", 42) }),
				Sync(func(ctx Context) { ctx.SetVar("y", 10) }),
				Sync(func(ctx Context) { ctx.SetVar("z", 5) }),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 42) }},
				Step{Stmt: func(ctx Context) { ctx.SetVar("y", 10) }},
				Step{Stmt: func(ctx Context) { ctx.SetVar("z", 5) }},
			},
		},
		{
			name: "ret block",
			prog: Program(Body(
				Ret(func(ctx Context) { ctx.SetVar("__return__", 42) }),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("__return__", 42) }},
				Exit{},
			},
		},
		{
			name: "pass block",
			prog: Program(Body(
				Pass(),
			)),
			wantInstrs: []Instruction{
				Nop{},
			},
		},
		{
			name: "if block without else",
			prog: Program(Body(
				If(func(ctx Context) bool { return true }, Body(
					Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
				), Body(Pass())),
			)),
			wantInstrs: []Instruction{
				Branch{Pred: func(ctx Context) bool { return true }, No: 3},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Jump{Loc: 4},
				Nop{},
			},
		},
		{
			name: "if block with else",
			prog: Program(Body(
				If(func(ctx Context) bool { return true }, Body(
					Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
				), Body(
					Sync(func(ctx Context) { ctx.SetVar("x", 2) }),
				)),
			)),
			wantInstrs: []Instruction{
				Branch{Pred: func(ctx Context) bool { return true }, No: 3},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Jump{Loc: 4},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 2) }},
			},
		},
		{
			name: "nested if blocks",
			prog: Program(Body(
				If(func(ctx Context) bool { return true }, Body(
					If(func(ctx Context) bool { return false }, Body(
						Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
					), Body(
						Sync(func(ctx Context) { ctx.SetVar("x", 2) }),
					)),
				), Body(Pass())),
			)),
			wantInstrs: []Instruction{
				Branch{Pred: func(ctx Context) bool { return true }, No: 6},
				Branch{Pred: func(ctx Context) bool { return false }, No: 4},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Jump{Loc: 5},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 2) }},
				Jump{Loc: 7},
				Nop{},
			},
		},
		{
			name: "await block",
			prog: Program(Body(
				Await(
					func(ctx Context) (Event, error) { return nil, nil },
					func(ctx Context, event Event) error { return nil },
				),
			)),
			wantInstrs: []Instruction{
				Select{
					Start: []StartFunc{
						func(ctx Context) (Event, error) { return nil, nil },
					},
					Trigger: []TriggerFunc{
						func(ctx Context, event Event) error { return nil },
					},
				},
			},
		},
		{
			name: "labeled block with goto",
			prog: Program(Body(
				BodyLabeled("loop",
					Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
					Goto("loop"),
				),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Jump{Loc: 0},
			},
		},
		{
			name: "labeled block with forward goto",
			prog: Program(Body(
				Goto("end"),
				Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
				BodyLabeled("end",
					Sync(func(ctx Context) { ctx.SetVar("y", 2) }),
				),
			)),
			wantInstrs: []Instruction{
				Jump{Loc: 2},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Step{Stmt: func(ctx Context) { ctx.SetVar("y", 2) }},
			},
		},
		{
			name: "multiple labels",
			prog: Program(Body(
				BodyLabeled("start",
					Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
				),
				BodyLabeled("middle",
					Sync(func(ctx Context) { ctx.SetVar("y", 2) }),
				),
				BodyLabeled("end",
					Sync(func(ctx Context) { ctx.SetVar("z", 3) }),
				),
				Goto("start"),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Step{Stmt: func(ctx Context) { ctx.SetVar("y", 2) }},
				Step{Stmt: func(ctx Context) { ctx.SetVar("z", 3) }},
				Jump{Loc: 0},
			},
		},
		{
			name: "stress test - nested if with goto and labels",
			prog: Program(Body(
				BodyLabeled("start",
					Sync(func(ctx Context) { ctx.SetVar("counter", 0) }),
				),
				If(
					func(ctx Context) bool { return ctx.GetVar("counter").(int) < 3 },
					Body(
						If(
							func(ctx Context) bool { return ctx.GetVar("counter").(int) == 0 },
							Body(
								Sync(func(ctx Context) { ctx.SetVar("x", 1) }),
								Goto("increment"),
							),
							Body(
								If(
									func(ctx Context) bool { return ctx.GetVar("counter").(int) == 1 },
									Body(
										Sync(func(ctx Context) { ctx.SetVar("x", 2) }),
										Goto("increment"),
									),
									Body(
										Sync(func(ctx Context) { ctx.SetVar("x", 3) }),
										Goto("increment"),
									),
								),
							),
						),
					),
					Body(
						Goto("end"),
					),
				),
				BodyLabeled(
					"increment",
					Sync(
						func(ctx Context) { ctx.SetVar("counter", ctx.GetVar("counter").(int)+1) },
					),
					Goto("start"),
				),
				BodyLabeled("end",
					Ret(func(ctx Context) { ctx.SetVar("__return__", ctx.GetVar("x")) }),
				),
			)),
			wantInstrs: []Instruction{
				Step{Stmt: func(ctx Context) { ctx.SetVar("counter", 0) }},
				Branch{
					Pred: func(ctx Context) bool { return ctx.GetVar("counter").(int) < 3 },
					No:   13,
				},
				Branch{
					Pred: func(ctx Context) bool { return ctx.GetVar("counter").(int) == 0 },
					No:   6,
				},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 1) }},
				Jump{Loc: 14},
				Jump{Loc: 12},
				Branch{
					Pred: func(ctx Context) bool { return ctx.GetVar("counter").(int) == 1 },
					No:   10,
				},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 2) }},
				Jump{Loc: 14},
				Jump{Loc: 12},
				Step{Stmt: func(ctx Context) { ctx.SetVar("x", 3) }},
				Jump{Loc: 14},
				Jump{Loc: 14},
				Jump{Loc: 16},
				Step{
					Stmt: func(ctx Context) { ctx.SetVar("counter", ctx.GetVar("counter").(int)+1) },
				},
				Jump{Loc: 0},
				Step{
					Stmt: func(ctx Context) { ctx.SetVar("__return__", ctx.GetVar("x")) },
				},
				Exit{},
			},
		},
	}

	runCompilerTests(t, tests)
}

type CompilerTestCase struct {
	name       string
	prog       ProgramBlock
	wantInstrs []Instruction
}

func runCompilerTests(t *testing.T, tests []CompilerTestCase) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotInstrs := Compile(tt.prog)

			if len(gotInstrs) != len(tt.wantInstrs) {
				t.Errorf(
					"Got %d instructions, want %d",
					len(gotInstrs),
					len(tt.wantInstrs),
				)
			}

			for i := range gotInstrs {
				if i >= len(tt.wantInstrs) {
					break
				}
				gotType := getInstrType(gotInstrs[i])
				wantType := getInstrType(tt.wantInstrs[i])
				if gotType != wantType {
					t.Errorf(
						"Instruction %d type mismatch: got %s, want %s",
						i,
						gotType,
						wantType,
					)
				}

				if jumpInstr, ok := gotInstrs[i].(Jump); ok {
					wantJump := tt.wantInstrs[i].(Jump)
					if jumpInstr.Loc != wantJump.Loc {
						t.Errorf(
							"Instruction %d jump location mismatch: got %d, want %d",
							i,
							jumpInstr.Loc,
							wantJump.Loc,
						)
					}
				}

				if branchInstr, ok := gotInstrs[i].(Branch); ok {
					wantBranch := tt.wantInstrs[i].(Branch)
					if branchInstr.No != wantBranch.No {
						t.Errorf(
							"Instruction %d branch no mismatch: got %d, want %d",
							i,
							branchInstr.No,
							wantBranch.No,
						)
					}
				}
			}
		})
	}
}

func getInstrType(instr Instruction) string {
	switch instr.(type) {
	case Step:
		return "Step"
	case Branch:
		return "Branch"
	case Select:
		return "Select"
	case Exit:
		return "Exit"
	case Jump:
		return "Jump"
	case Nop:
		return "Nop"
	default:
		return "Unknown"
	}
}
