package transpilers

import (
	"fmt"
	"maps"
)

type volatileRead struct {
	name string
	node Node
}

type VolatileReadsWatch struct {
	watchedVolatiles map[string]bool
	volatileReads    []volatileRead
	suspends         int
}

type Context struct {
	varTypes                map[string]string
	varsVolatileInvalidated map[string]bool
	suspends                int
	retType                 string
	stmts                   []string
	watchedVolatiles        map[string]bool
	volatileReads           []volatileRead
	isVolatile              func(string) bool
}

func NewContext(isVolatile func(string) bool) *Context {
	return &Context{
		varTypes:                make(map[string]string),
		varsVolatileInvalidated: make(map[string]bool),
		isVolatile:              isVolatile,
	}
}

func (ctx *Context) Emit(stmt string) {
	ctx.stmts = append(ctx.stmts, stmt)
}

func (ctx *Context) EmitSuspend(stmt string) {
	ctx.Emit(stmt)
	ctx.MarkSuspend()
}

func (ctx *Context) DrainStmts() []string {
	stmts := ctx.stmts
	ctx.stmts = []string{}

	return stmts
}

func (ctx *Context) MarkSuspend() {
	ctx.suspends++

	for name, varType := range ctx.varTypes {
		if ctx.isVolatile(varType) {
			ctx.varsVolatileInvalidated[name] = true
		}
	}
}

func (ctx *Context) DefineVar(name string, varType string) {
	ctx.varTypes[name] = varType
	delete(ctx.varsVolatileInvalidated, name)
	delete(ctx.watchedVolatiles, name)
}

func (ctx *Context) VarType(name string) (string, bool) {
	varType, exists := ctx.varTypes[name]

	return varType, exists
}

func (ctx *Context) IsInvalidatedVolatile(name string) bool {
	return ctx.varsVolatileInvalidated[name]
}

func (ctx *Context) SetRetType(retType string) {
	ctx.retType = retType
}

func (ctx *Context) ReturnType() string {
	return ctx.retType
}

type BranchVolatiles struct {
	entry  map[string]bool
	merged map[string]bool
}

func (ctx *Context) BeginBranchVolatiles() BranchVolatiles {
	return BranchVolatiles{
		entry:  maps.Clone(ctx.varsVolatileInvalidated),
		merged: maps.Clone(ctx.varsVolatileInvalidated),
	}
}

func (ctx *Context) NextBranchVolatiles(branch BranchVolatiles) {
	maps.Copy(branch.merged, ctx.varsVolatileInvalidated)
	ctx.varsVolatileInvalidated = maps.Clone(branch.entry)
}

func (ctx *Context) EndBranchVolatiles(branch BranchVolatiles) {
	ctx.varsVolatileInvalidated = branch.merged
}

func (ctx *Context) BeginVolatileReadsWatch() VolatileReadsWatch {
	prev := VolatileReadsWatch{
		watchedVolatiles: ctx.watchedVolatiles,
		volatileReads:    ctx.volatileReads,
		suspends:         ctx.suspends,
	}

	ctx.watchedVolatiles = make(map[string]bool)
	for name, varType := range ctx.varTypes {
		if ctx.isVolatile(varType) {
			ctx.watchedVolatiles[name] = true
		}
	}
	ctx.volatileReads = nil

	return prev
}

func (ctx *Context) EndVolatileReadsWatch(prev VolatileReadsWatch) error {
	reads := ctx.volatileReads

	merged := prev.volatileReads
	for _, read := range reads {
		if prev.watchedVolatiles[read.name] {
			merged = append(merged, read)
		}
	}

	ctx.watchedVolatiles = prev.watchedVolatiles
	ctx.volatileReads = merged

	if ctx.suspends == prev.suspends || len(reads) == 0 {
		return nil
	}

	return &TranspileError{
		Message: fmt.Sprintf("cannot hold %s across await point", reads[0].name),
		Node:    reads[0].node,
	}
}

func (ctx *Context) RecordVolatileRead(name string, node Node) {
	if !ctx.watchedVolatiles[name] {
		return
	}

	ctx.volatileReads = append(
		ctx.volatileReads, volatileRead{name: name, node: node},
	)
}
