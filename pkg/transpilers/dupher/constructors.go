package dupher

import (
	"fmt"
	"strconv"
	"strings"
)

func bodyWrap(stmts []string, depth int, label string, line int) string {
	var result string
	if label != "" {
		result = bodyLabelStartWrap(label, line)
	} else {
		result = fmt.Sprintf("ds.Body(%d,\n", line)
	}

	for _, stmt := range stmts {
		result += stmt + ",\n"
	}
	result += indentStmt(depth-1, ")")

	return result
}

func label(position int) string {
	return fmt.Sprintf("__label_%d__", position)
}

func retVar(position int, idx int) string {
	return fmt.Sprintf("__temp_%d_%d__", position, idx)
}

func sliceType(elemType string) string {
	return fmt.Sprintf("[]%s", elemType)
}

func mapType(keyType, valType string) string {
	return fmt.Sprintf("map[%s]%s", keyType, valType)
}

func mapLitPrefix(keyType, valType string) string {
	return fmt.Sprintf("map[%s]%s{", keyType, valType)
}

func isVolatile(typ string) bool {
	return typ == "ds.WriteRespFuncRef"
}

func binaryOp(left, op, right string) string {
	return fmt.Sprintf("((%s) %s (%s))", left, op, right)
}

func unaryOp(op, operand string) string {
	return fmt.Sprintf("(%s(%s))", op, operand)
}

func subscript(array, index string) string {
	return fmt.Sprintf("%s[%s]", array, index)
}

func addOp(operand string) string {
	return fmt.Sprintf("(%s + 1)", operand)
}

func lenCompare(counter, array string) string {
	return fmt.Sprintf("(%s < len(%s))", counter, array)
}

func stringLit(value string) string {
	return fmt.Sprintf("\"%s\"", value)
}

func sliceLitPrefix(elemType string) string {
	return fmt.Sprintf("[]%s{", elemType)
}

func funcLit(returnType, body string) string {
	return fmt.Sprintf("func(ctx ds.Context) %s { return %s }", returnType, body)
}

func retFunc(varNames []string, retTypes []string) string {
	params := []string{}
	setVars := []string{}

	for i, varName := range varNames {
		paramName := fmt.Sprintf("value%d", i)
		params = append(params, fmt.Sprintf("%s %s", paramName, retTypes[i]))
		setVars = append(setVars, setVarMaybeVolatile(varName, paramName, retTypes[i]))
	}

	return fmt.Sprintf(
		"func(ctx ds.Context, %s) { %s }",
		strings.Join(params, ", "),
		strings.Join(setVars, "; "),
	)
}

func package_(name string) string {
	return fmt.Sprintf("package %s\n", name)
}

var builtins = map[string]bool{"sync": true}

func dupherImport(imports []ImportDeclNode) string {
	result := "import (\n\tds \"github.com/RainingComputers/deepslate/pkg\"\n"

	for _, importDecl := range imports {
		for _, spec := range importDecl.Specs {
			if builtins[spec.Path] {
				continue
			}

			result += fmt.Sprintf("\t\"%s\"\n", spec.Path)
		}
	}

	result += ")\n"

	return result
}

func trimSpecSuffix(name string) string {
	return strings.TrimSuffix(name, "Spec")
}

func genericFuncName(name string, typeParam string) string {
	return fmt.Sprintf("%s[%s]", name, typeParam)
}

func flowFunc(name, body, source string) string {
	return fmt.Sprintf(
		"func %s() ds.ProgramBlock {\n"+
			"\treturn ds.Program(%s, %s, %s)\n}\n",
		name,
		body,
		strconv.Quote(source),
		strconv.Quote(name),
	)
}

func indentStmt(depth int, stmt string) string {
	return fmt.Sprintf("%s%s", strings.Repeat("\t", depth), stmt)
}

func elemWithComma(elem string) string {
	return fmt.Sprintf("%s, ", elem)
}

func bodyLabelStartWrap(label string, line int) string {
	return fmt.Sprintf("ds.BodyLabeled(%d, \"%s\",\n", line, label)
}

func syncWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Sync(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func retWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Ret(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func impureWrap(stmt string, line int) string {
	return fmt.Sprintf("ds.Impure(%d, func(ctx ds.Context) { %s })", line, stmt)
}

func ifWrap(cond string, yes string, no string, line int) string {
	return fmt.Sprintf(
		"ds.If(%d, func(ctx ds.Context) bool { return %s }, %s, %s)",
		line,
		cond,
		yes,
		no,
	)
}

func destructure(callStr string, count int) (string, []string) {
	destVars := make([]string, count)

	for i := range count {
		destVars[i] = fmt.Sprintf("r%d", i)
	}

	destStr := fmt.Sprintf(
		"%s := %s", strings.Join(destVars, ", "), callStr,
	)

	return destStr, destVars
}

func funcCallBlock(pkg string, funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")

	if pkg == "" {
		return fmt.Sprintf("%s(%s)", funcName, argsStr)
	}

	return fmt.Sprintf("%s.%s(%s)", pkg, funcName, argsStr)
}

func funcCallPure(pkg string, funcName string, args []string) string {
	argsStr := strings.Join(args, ", ")

	if pkg == "" {
		return fmt.Sprintf("%s(%s)", funcName, argsStr)
	}

	return fmt.Sprintf("%s.%s(%s)", pkg, funcName, argsStr)
}

func funcCallImpure(
	pkg string,
	funcName string,
	args []string,
	retVarNames []string,
	line int,
) string {
	callStr := funcCallPure(pkg, funcName, args)

	if len(retVarNames) == 0 {
		return impureWrap(callStr, line)
	}

	if len(retVarNames) == 1 {
		stmt := setVar(retVarNames[0], callStr)
		return impureWrap(stmt, line)
	}

	destStr, destVars := destructure(callStr, len(retVarNames))

	var setVars []string
	for i, varName := range retVarNames {
		setVars = append(setVars, setVar(varName, destVars[i]))
	}

	stmt := destStr + "; " + strings.Join(setVars, "; ")

	return impureWrap(stmt, line)
}

func getVar(name string, typ string) string {
	if typ == "*string" {
		return fmt.Sprintf("ds.GetError(ctx, \"%s\")", name)
	}

	if isVolatile(typ) {
		return fmt.Sprintf("ds.GetVolatileVar[%s](ctx, \"%s\")", typ, name)
	}

	return fmt.Sprintf("ds.GetVar[%s](ctx, \"%s\")", typ, name)
}

func setVar(name string, value string) string {
	return fmt.Sprintf("ctx.SetVar(\"%s\", (%s))", name, value)
}

func setVolatileVar(name string, value string) string {
	return fmt.Sprintf("ctx.SetVolatileVar(\"%s\", (%s))", name, value)
}

func setVarMaybeVolatile(name string, value string, varType string) string {
	if isVolatile(varType) {
		return setVolatileVar(name, value)
	}

	return setVar(name, value)
}

func emptyBody(line int) string {
	return fmt.Sprintf("ds.Body(%d, ds.Pass(%d))", line, line)
}

func gotoWrap(name string, line int) string {
	return fmt.Sprintf("ds.Goto(%d, \"%s\")", line, name)
}

func funcCallProgram(
	funcName string, entries []string, retVarName string, line int,
) string {
	argsStr := strings.Join(entries, ", ")
	return subProgramWrap(funcName, argsStr, retVarName, line)
}

func subProgramWrap(programName, args string, retVarName string, line int) string {
	return fmt.Sprintf(
		"ds.SubProgram(%d, %s,\n"+
			"\t\tfunc(ctx ds.Context) map[string]any "+
			"{ return map[string]any{%s} },\n"+
			"\t\tfunc(ctx ds.Context, id string) { ctx.SetVar(\"%s\", id) })",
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
		"ds.Call(%d, %s, %s,\n"+
			"\t\tfunc(ctx ds.Context) map[string]any "+
			"{ return map[string]any{%s} },\n"+
			"\t\t[]func(ds.Context, ds.Context){%s})",
		line,
		strconv.Quote(label),
		strconv.Quote(programName),
		strings.Join(entries, ", "),
		strings.Join(retEntries, ", "),
	)
}

func callRetEntry(
	retVarName string, retType string, retIdx int,
) string {
	return fmt.Sprintf(
		"func(ctx ds.Context, calleeCtx ds.Context) "+
			"{ ctx.SetVar(\"%s\", "+
			"ds.GetReturn[%s](calleeCtx, %d)) }",
		retVarName,
		retType,
		retIdx,
	)
}

func chanCreateWrap(varName string, line int) string {
	return fmt.Sprintf(
		"ds.Chan(%d, func(ctx ds.Context, id string) { ctx.SetVar(\"%s\", id) })",
		line,
		varName,
	)
}

func sendWrap(chanVar string, chanType string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.Send(%d, "+
			"func(ctx ds.Context) string "+
			"{ return ds.GetVar[%s](ctx, \"%s\") }, "+
			"func(ctx ds.Context) any "+
			"{ return %s })",
		line,
		chanType,
		chanVar,
		valueExpr,
	)
}

func recvWrap(
	chanVar string,
	chanType string,
	elemType string,
	retVarName string,
	line int,
) string {
	return fmt.Sprintf(
		"ds.Recv[%s](%d, "+
			"func(ctx ds.Context) string "+
			"{ return ds.GetVar[%s](ctx, \"%s\") }, "+
			"func(ctx ds.Context, v %s) "+
			"{ ctx.SetVar(\"%s\", v) })",
		elemType,
		line,
		chanType,
		chanVar,
		elemType,
		retVarName,
	)
}

func waitGroupCreateWrap(varName string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.WaitGroup(%d, func(ctx ds.Context) int { return %s }, "+
			"func(ctx ds.Context, id string) { ctx.SetVar(\"%s\", id) })",
		line,
		valueExpr,
		varName,
	)
}

func waitGroupAddWrap(groupVar string, valueExpr string, line int) string {
	return fmt.Sprintf(
		"ds.WaitGroupAdd(%d, "+
			"func(ctx ds.Context) string "+
			"{ return ds.GetVar[ds.WgRef](ctx, \"%s\") }, "+
			"func(ctx ds.Context) int { return %s })",
		line,
		groupVar,
		valueExpr,
	)
}

func doneWrap(groupVar string, line int) string {
	return fmt.Sprintf(
		"ds.Done(%d, func(ctx ds.Context) string "+
			"{ return ds.GetVar[ds.WgRef](ctx, \"%s\") })",
		line,
		groupVar,
	)
}

func waitWrap(groupVar string, line int) string {
	return fmt.Sprintf(
		"ds.Wait(%d, func(ctx ds.Context) string "+
			"{ return ds.GetVar[ds.WgRef](ctx, \"%s\") })",
		line,
		groupVar,
	)
}

func mutexCreateWrap(varName string, line int) string {
	return fmt.Sprintf(
		"ds.MutexCreate(%d, "+
			"func(ctx ds.Context, id string) "+
			"{ ctx.SetVar(\"%s\", id) })",
		line,
		varName,
	)
}

func acquireWrap(identVar string, line int) string {
	return fmt.Sprintf(
		"ds.Acquire(%d, func(ctx ds.Context) string "+
			"{ return ds.GetVar[ds.MutexRef](ctx, \"%s\") })",
		line,
		identVar,
	)
}

func releaseWrap(identVar string, line int) string {
	return fmt.Sprintf(
		"ds.Release(%d, func(ctx ds.Context) string "+
			"{ return ds.GetVar[ds.MutexRef](ctx, \"%s\") })",
		line,
		identVar,
	)
}

func recvAnyWrap(
	chanVars []string, chanTypes []string,
	dataVar string, idxVar string, hasDefault bool, line int,
) string {
	var idFuncs []string
	for i, chanVar := range chanVars {
		idFuncs = append(idFuncs, fmt.Sprintf(
			"func(ctx ds.Context) string { return ds.GetVar[%s](ctx, \"%s\") }",
			chanTypes[i],
			chanVar,
		))
	}

	return fmt.Sprintf(
		"ds.RecvAny(%d, []func(ds.Context) string{%s}, "+
			"func(ctx ds.Context, data []byte, idx int) "+
			"{ ctx.SetVar(\"%s\", data); "+
			"ctx.SetVar(\"%s\", idx) }, %t)",
		line,
		strings.Join(idFuncs, ", "),
		dataVar,
		idxVar,
		hasDefault,
	)
}

func deserWrap(dataVar string, elemType string, targetVar string, line int) string {
	return fmt.Sprintf(
		"ds.Deser[%s](%d, "+
			"func(ctx ds.Context) []byte "+
			"{ return ds.GetVar[[]byte](ctx, \"%s\") }, "+
			"func(ctx ds.Context, v %s) "+
			"{ ctx.SetVar(\"%s\", v) })",
		elemType,
		line,
		dataVar,
		elemType,
		targetVar,
	)
}

func selectIdxCheck(idxVar string, idx int) string {
	return fmt.Sprintf(
		"(ds.GetVar[int](ctx, \"%s\") == %d)",
		idxVar,
		idx,
	)
}
