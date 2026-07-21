package dython

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func indent(depth int) string {
	return strings.Repeat("    ", depth)
}

func bodyWrap(stmts []string, depth int, label string, line int) string {
	var result string
	if label != "" {
		result = fmt.Sprintf("ds.body_labeled(%d, \"%s\",\n", line, label)
	} else {
		result = fmt.Sprintf("ds.body(%d,\n", line)
	}

	for i, stmt := range stmts {
		if i == len(stmts)-1 {
			result += stmt + ")"
		} else {
			result += stmt + ",\n"
		}
	}

	return result
}

func label(position int) string {
	return fmt.Sprintf("__label_%d__", position)
}

func retVar(position int, idx int) string {
	return fmt.Sprintf("__temp_%d_%d__", position, idx)
}

func listType(elemType string) string {
	return fmt.Sprintf("list[%s]", elemType)
}

func dictType(keyType, valType string) string {
	return fmt.Sprintf("dict[%s, %s]", keyType, valType)
}

func dict(entries []string) string {
	return "{" + strings.Join(entries, ", ") + "}"
}

func emptyDict() string {
	return "{}"
}

func isList(typ string) bool {
	return strings.HasPrefix(typ, "list[")
}

func isDict(typ string) bool {
	return strings.HasPrefix(typ, "dict[")
}

func isChanRef(typ string) bool {
	return strings.HasPrefix(typ, "ds.ChanRef[")
}

func isVolatile(typ string) bool {
	return typ == "ds.WriteRespFuncRef" || typ == "ds.HttpListenExclHandle"
}

func binaryOp(left, op, right string) string {
	return fmt.Sprintf("(%s) %s (%s)", left, op, right)
}

func unaryOp(op, operand string) string {
	return fmt.Sprintf("(%s%s)", op, operand)
}

func subscript(array, index string) string {
	return fmt.Sprintf("%s[%s]", array, index)
}

func inc(operand string) string {
	return fmt.Sprintf("(%s + 1)", operand)
}

func lenCompare(counter, array string) string {
	return fmt.Sprintf("(%s < len(%s))", counter, array)
}

func stringLit(value string) string {
	return fmt.Sprintf("\"%s\"", value)
}

func bytesLit(value string) string {
	return fmt.Sprintf("b\"%s\"", value)
}

func list(elems []string) string {
	return "[" + strings.Join(elems, ", ") + "]"
}

func funcLit(body string) string {
	return fmt.Sprintf("lambda ctx: %s", body)
}

func retFunc(varName string, retType string) string {
	return fmt.Sprintf(
		"lambda ctx, value: (%s)",
		setVarMaybeVolatile(varName, "value", retType),
	)
}

func dupherImport() string {
	return "from deepslate import blocks as ds\n"
}

func flowFunc(name, body, source string) string {
	return fmt.Sprintf(
		"def %s() -> ds.ProgramBlock:\n    return ds.program(%s, %s, %s)\n",
		name,
		body,
		strconv.Quote(source),
		strconv.Quote(name),
	)
}

func indentStmt(depth int, stmt string) string {
	return fmt.Sprintf("%s%s", indent(depth), stmt)
}

func syncWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.sync(%d, lambda ctx: %s)", line, stmt)
}

func retWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.ret(%d, lambda ctx: %s)", line, stmt)
}

func impureWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.impure(%d, lambda ctx: %s)", line, stmt)
}

func ifWrap(cond string, yes string, no string, line int) string {
	return fmt.Sprintf(
		"ds.if_(%d, lambda ctx: %s, %s, %s)",
		line,
		cond,
		yes,
		no,
	)
}

func funcCallBlock(funcName string, args []string, typeParam string) string {
	if typeParam != "" {
		args = slices.Insert(args, len(args)-1, typeParam)
	}

	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s.impl(%s)", funcName, argsStr)
}

func funcCallPure(funcName string, args []string, typeParam string) string {
	if typeParam != "" {
		args = append(args, typeParam)
	}

	argsStr := strings.Join(args, ", ")
	return fmt.Sprintf("%s(%s)", funcName, argsStr)
}

func funcCallImpure(
	funcName string,
	args []string,
	typeParam string,
	retVarName string,
	line int,
) string {
	callStr := funcCallBlock(funcName, args, typeParam)

	var stmt string
	if retVarName != "" {
		stmt = setVar(retVarName, callStr)
	} else {
		stmt = callStr
	}

	return impureWrap(stmt, line)
}

func getVar(name string, typ string) string {
	if typ == "error" {
		return fmt.Sprintf("ds.err_cast(ctx.get_var(\"%s\"))", name)
	}

	if isVolatile(typ) {
		return fmt.Sprintf("ctx.get_volatile_var(\"%s\")", name)
	}

	return fmt.Sprintf("ctx.get_var(\"%s\", %s)", name, typ)
}

func setVar(name string, value string) string {
	return fmt.Sprintf("ctx.set_var(\"%s\", (%s))", name, value)
}

func setVolatileVar(name string, value string) string {
	return fmt.Sprintf("ctx.set_volatile_var(\"%s\", (%s))", name, value)
}

func setVarMaybeVolatile(name string, value string, varType string) string {
	if isVolatile(varType) {
		return setVolatileVar(name, value)
	}

	return setVar(name, value)
}

func isinstanceCondn(value, typ string) string {
	return fmt.Sprintf("isinstance(%s, %s)", value, typ)
}

func emptyBody(line int) string {
	return fmt.Sprintf("ds.body(%d, ds.pass_(%d))", line, line)
}

func gotoWrap(name string, line int) string {
	return fmt.Sprintf("ds.goto(%d, \"%s\")", line, name)
}

func funcCallProgram(
	funcName string, entries []string, retVarName string, line int,
) string {
	argsStr := strings.Join(entries, ", ")
	return subProgramWrap(funcName, argsStr, retVarName, line)
}

func subProgramWrap(programName, args string, retVarName string, line int) string {
	return fmt.Sprintf(
		"ds.sub_program(%d, %s, lambda ctx: {%s},\n"+
			"        lambda ctx, id: ctx.set_var(\"%s\", id))",
		line,
		strconv.Quote(programName),
		args,
		retVarName,
	)
}

func callWrap(
	label string, programName string, entries []string,
	retEntries []string, line int,
) string {
	return fmt.Sprintf(
		"ds.call(%d, %s, %s, lambda ctx: {%s},\n"+
			"        [%s])",
		line,
		strconv.Quote(label),
		strconv.Quote(programName),
		strings.Join(entries, ", "),
		strings.Join(retEntries, ", "),
	)
}

func callRetEntry(retVarName string, retType string, retIdx int) string {
	return fmt.Sprintf(
		"lambda ctx, callee_ctx: "+
			"ctx.set_var(\"%s\", ds.get_return(callee_ctx, %d, %s))",
		retVarName,
		retIdx,
		retType,
	)
}

func chanCreateWrap(varName string, line int) string {
	return fmt.Sprintf(
		"ds.chan(%d, lambda ctx, id: ctx.set_var(\"%s\", id))",
		line,
		varName,
	)
}

func sendWrap(queueVar string, chanType string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.send(%d, lambda ctx: ctx.get_var(\"%s\", %s), "+
			"lambda ctx: %s)",
		line,
		queueVar,
		chanType,
		valueExpr,
	)
}

func recvWrap(
	queueVar string,
	chanType string,
	elemType string,
	retVarName string,
	line int,
) string {
	return fmt.Sprintf(
		"ds.recv(%d, lambda ctx: ctx.get_var(\"%s\", %s), "+
			"lambda ctx, v: ctx.set_var(\"%s\", v), %s)",
		line,
		queueVar,
		chanType,
		retVarName,
		elemType,
	)
}

func waitGroupCreateWrap(varName string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.wait_group(%d, lambda ctx: %s, "+
			"lambda ctx, id: ctx.set_var(\"%s\", id))",
		line,
		valueExpr,
		varName,
	)
}

func waitGroupAddWrap(groupVar string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.wait_group_add(%d, lambda ctx: ctx.get_var(\"%s\", ds.WgRef), "+
			"lambda ctx: %s)",
		line,
		groupVar,
		valueExpr,
	)
}

func doneWrapBlock(groupVar string, line int) string {
	return fmt.Sprintf(
		"ds.done(%d, lambda ctx: ctx.get_var(\"%s\", ds.WgRef))",
		line,
		groupVar,
	)
}

func waitWrapBlock(groupVar string, line int) string {
	return fmt.Sprintf(
		"ds.wait(%d, lambda ctx: ctx.get_var(\"%s\", ds.WgRef))",
		line,
		groupVar,
	)
}

func mutexCreateWrap(varName string, line int) string {
	return fmt.Sprintf(
		"ds.mutex(%d, lambda ctx, id: ctx.set_var(\"%s\", id))",
		line,
		varName,
	)
}

func acquireWrapBlock(identVar string, line int) string {
	return fmt.Sprintf(
		"ds.acquire(%d, lambda ctx: ctx.get_var(\"%s\", ds.MutexRef))",
		line,
		identVar,
	)
}

func releaseWrapBlock(identVar string, line int) string {
	return fmt.Sprintf(
		"ds.release(%d, lambda ctx: ctx.get_var(\"%s\", ds.MutexRef))",
		line,
		identVar,
	)
}

func recvAnyWrap(
	chanVars []string, chanTypes []string,
	dataVar string, idxVar string, hasDefault bool, line int,
) string {
	var idExprs []string
	for i, chanVar := range chanVars {
		idExprs = append(idExprs, fmt.Sprintf(
			"ctx.get_var(\"%s\", %s)",
			chanVar,
			chanTypes[i],
		))
	}

	defaultArg := "False"
	if hasDefault {
		defaultArg = "True"
	}

	return fmt.Sprintf(
		"ds.recv_any(%d, %d, %s, lambda ctx: [%s], "+
			"lambda ctx, data, idx: (%s, %s))",
		line,
		len(chanVars),
		defaultArg,
		strings.Join(idExprs, ", "),
		setVar(dataVar, "data"),
		setVar(idxVar, "idx"),
	)
}

func deserWrap(dataVar string, elemType string, targetVar string, line int) string {
	return fmt.Sprintf(
		"ds.deser(%d, lambda ctx: ctx.get_var(\"%s\", bytes), %s, "+
			"lambda ctx, v: %s)",
		line,
		dataVar,
		elemType,
		setVar(targetVar, "v"),
	)
}

func selectIdxCheck(idxVar string, idx int) string {
	return fmt.Sprintf(
		"(ctx.get_var(\"%s\", int) == %d)",
		idxVar,
		idx,
	)
}
