package runtime

type Instruction interface{ InstrLine() int }

type Step struct {
	Stmt func(Context)
	Line int
}
type Branch struct {
	Pred func(Context) bool
	No   int
	Line int
}
type Select struct {
	Start   []StartFunc
	Trigger []TriggerFunc
	Line    int
}
type Enter struct {
	Label      string
	Program    string
	Args       func(Context) map[string]any
	CalleeDone CalleeDoneTriggerFunc
	Line       int
}
type Exit struct {
	Line int
}
type Jump struct {
	Loc  int
	Line int
}
type Nop struct {
	Line int
}

func (s Step) InstrLine() int   { return s.Line }
func (b Branch) InstrLine() int { return b.Line }
func (s Select) InstrLine() int { return s.Line }
func (e Enter) InstrLine() int  { return e.Line }
func (e Exit) InstrLine() int   { return e.Line }
func (j Jump) InstrLine() int   { return j.Line }
func (n Nop) InstrLine() int    { return n.Line }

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
		starts := make([]StartFunc, len(b.futs))
		triggers := make([]TriggerFunc, len(b.futs))
		for i, f := range b.futs {
			starts[i] = f.start
			triggers[i] = f.trigger
		}

		ctx.instructions = append(ctx.instructions, Select{
			Start:   starts,
			Trigger: triggers,
			Line:    b.line,
		})

	case CallBlock:
		ctx.instructions = append(ctx.instructions, Enter{
			Label:      b.label,
			Program:    b.program,
			Args:       b.args,
			CalleeDone: b.calleeDone,
			Line:       b.line,
		})

	case SyncBlock:
		ctx.instructions = append(ctx.instructions, Step{Stmt: b.stmt, Line: b.line})

	case RetBlock:
		ctx.instructions = append(ctx.instructions, Step{Stmt: b.stmt, Line: b.line})
		ctx.instructions = append(ctx.instructions, Exit{Line: b.line})

	case IfBlock:
		branchIdx := len(ctx.instructions)
		ctx.instructions = append(ctx.instructions, Nop{Line: b.line})

		compileBlock(ctx, b.yes)

		jumpIdx := len(ctx.instructions)
		ctx.instructions = append(ctx.instructions, Nop{Line: b.line})

		noIdx := len(ctx.instructions)
		compileBlock(ctx, b.no)
		endIdx := len(ctx.instructions)

		ctx.instructions[branchIdx] = Branch{Pred: b.expr, No: noIdx, Line: b.line}
		ctx.instructions[jumpIdx] = Jump{Loc: endIdx, Line: b.line}

	case PassBlock:
		ctx.instructions = append(ctx.instructions, Nop{Line: b.line})

	case GotoBlock:
		jumpIdx := len(ctx.instructions)
		ctx.jumps[jumpIdx] = b.name
		ctx.instructions = append(ctx.instructions, Jump{Loc: -1, Line: b.line})
	}
}

func patchJumps(ctx *compileContext) {
	for idx, label := range ctx.jumps {
		jump := ctx.instructions[idx].(Jump)
		ctx.instructions[idx] = Jump{Loc: ctx.labels[label], Line: jump.Line}
	}
}
