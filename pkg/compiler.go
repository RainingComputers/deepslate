package dupher

import "github.com/RainingComputers/dupher/pkg/platforms"

type Instruction interface{ isInstr() }

type Step struct{ Stmt func(*platforms.Context) }
type Branch struct {
	Pred func(*platforms.Context) bool
	No   int
}
type Select struct {
	Start   []StartFunc
	Trigger []TriggerFunc
}
type Exit struct{}
type Jump struct{ Loc int }
type Nop struct{}

func (Step) isInstr()   {}
func (Branch) isInstr() {}
func (Select) isInstr() {}
func (Exit) isInstr()   {}
func (Jump) isInstr()   {}
func (Nop) isInstr()    {}

type compileContext struct {
	instructions []Instruction
	labels       map[string]int
	jumps        map[int]string
}

func Compile(prog ProgramBlock) []Instruction {
	ctx := &compileContext{
		instructions: []Instruction{},
		labels:       make(map[string]int),
		jumps:        make(map[int]string),
	}

	compileBlock(ctx, prog.body)
	patchJumps(ctx)

	return ctx.instructions
}

func compileBlock(ctx *compileContext, blk Block) {
	switch b := blk.(type) {
	case BodyBlock:
		for _, stmt := range b.stmts {
			compileBlock(ctx, stmt)
		}

	case BodyLabeledBlock:
		ctx.labels[b.label] = len(ctx.instructions)
		for _, stmt := range b.stmts {
			compileBlock(ctx, stmt)
		}

	case AwaitBlock:
		ctx.instructions = append(ctx.instructions, Select{
			Start:   []StartFunc{b.fut.start},
			Trigger: []TriggerFunc{b.fut.trigger},
		})

	case SyncBlock:
		ctx.instructions = append(ctx.instructions, Step{Stmt: b.stmt})

	case RetBlock:
		ctx.instructions = append(ctx.instructions, Step{Stmt: b.stmt})
		ctx.instructions = append(ctx.instructions, Exit{})

	case IfBlock:
		branchIdx := len(ctx.instructions)
		ctx.instructions = append(ctx.instructions, Nop{})

		compileBlock(ctx, b.yes)

		jumpIdx := len(ctx.instructions)
		ctx.instructions = append(ctx.instructions, Nop{})

		noIdx := len(ctx.instructions)
		compileBlock(ctx, b.no)
		endIdx := len(ctx.instructions)

		ctx.instructions[branchIdx] = Branch{Pred: b.expr, No: noIdx}
		ctx.instructions[jumpIdx] = Jump{Loc: endIdx}

	case PassBlock:
		ctx.instructions = append(ctx.instructions, Nop{})

	case GotoBlock:
		jumpIdx := len(ctx.instructions)
		ctx.jumps[jumpIdx] = b.name
		ctx.instructions = append(ctx.instructions, Jump{Loc: -1})
	}
}

func patchJumps(ctx *compileContext) {
	for idx, label := range ctx.jumps {
		ctx.instructions[idx] = Jump{Loc: ctx.labels[label]}
	}
}
