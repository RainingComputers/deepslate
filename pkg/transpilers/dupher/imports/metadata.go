package imports

import (
	"fmt"
	"go/types"
	"path"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"golang.org/x/tools/go/packages"
)

var contextPkgPaths = []string{
	"github.com/RainingComputers/deepslate/pkg/platforms",
	"github.com/RainingComputers/deepslate/pkg/runtimes/dupher",
	"github.com/RainingComputers/deepslate/pkg",
}

var blockPkgPaths = []string{
	"github.com/RainingComputers/deepslate/pkg/runtimes/dupher",
	"github.com/RainingComputers/deepslate/pkg",
}

var basicTypes = map[string]bool{
	"int":     true,
	"bool":    true,
	"string":  true,
	"float64": true,
	"byte":    true,
}

type FuncType = transpilers.FuncType

const (
	FuncTypePure    = transpilers.FuncTypePure
	FuncTypeImpure  = transpilers.FuncTypeImpure
	FuncTypeBlock   = transpilers.FuncTypeBlock
	FuncTypeProgram = transpilers.FuncTypeProgram
)

type FuncMetadata = transpilers.FuncMetadata

type ImportMetadata = transpilers.ImportMetadata

func LoadImports(
	importPaths []string, dir string,
) (map[string]ImportMetadata, error) {
	pkgMap, err := loadPackages(importPaths, dir)
	if err != nil {
		return nil, err
	}

	result := make(map[string]ImportMetadata)
	for _, importPath := range importPaths {
		if importPath == "github.com/RainingComputers/deepslate/pkg" {
			return nil, &ImportError{
				Message: "direct import of runtime package is not allowed",
			}
		}

		pkg, ok := pkgMap[importPath]
		if !ok {
			return nil, &ImportError{
				Message: fmt.Sprintf("package %s not found", importPath),
			}
		}

		meta, err := importMetadata(importPath, pkg)
		if err != nil {
			return nil, err
		}

		result[packageName(importPath)] = meta
	}

	dotMeta, err := importMetadata(".", pkgMap["."])
	if err != nil {
		return nil, err
	}
	result[""] = dotMeta

	return result, nil
}

func loadPackages(
	paths []string, dir string,
) (map[string]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedTypes | packages.NeedTypesInfo | packages.NeedSyntax,
		Dir:  dir,
	}

	pkgs, err := packages.Load(cfg, paths...)
	if err != nil {
		return nil, err
	}

	pkgMap := make(map[string]*packages.Package, len(pkgs))
	for _, pkg := range pkgs {
		pkgMap[pkg.ID] = pkg
	}

	dotPkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, err
	}

	for _, pkg := range dotPkgs {
		pkgMap["."] = pkg
	}

	return pkgMap, nil
}

func packageName(importPath string) string {
	if importPath == "." {
		return ""
	}

	return path.Base(strings.Trim(importPath, "\""))
}

func importMetadata(
	importPath string,
	pkg *packages.Package,
) (ImportMetadata, error) {
	if len(pkg.Errors) > 0 {
		return ImportMetadata{}, &ImportError{
			Message: fmt.Sprintf(
				"errors loading package %s: %v", importPath, pkg.Errors[0],
			),
		}
	}

	if pkg.Types == nil || pkg.TypesInfo == nil || pkg.Syntax == nil {
		return ImportMetadata{}, &ImportError{
			Message: fmt.Sprintf(
				"type and syntax information not available for package %s", importPath,
			),
		}
	}

	scope := pkg.Types.Scope()

	funcs, err := collectDirectives(pkg)
	if err != nil {
		return ImportMetadata{}, err
	}

	funcMeta := make(map[string]FuncMetadata)

	collectPureFuncs(funcs, funcMeta)
	collectImpureFuncs(funcs, funcMeta)
	collectBlockFuncs(scope, funcs, funcMeta)
	collectProgramFuncs(scope, funcs, funcMeta)

	return ImportMetadata{Funcs: funcMeta}, nil
}

func collectPureFuncs(
	funcs map[string]map[string]annotatedFunc,
	meta map[string]FuncMetadata,
) {
	for name, annotated := range funcs["pure"] {
		sig := annotated.fn.Type().(*types.Signature)
		funcName, funcMeta := nonBlockFuncMetadata(name, sig, FuncTypePure)

		meta[funcName] = funcMeta
	}
}

func collectImpureFuncs(
	funcs map[string]map[string]annotatedFunc,
	meta map[string]FuncMetadata,
) {
	for name, annotated := range funcs["impure"] {
		sig := annotated.fn.Type().(*types.Signature)
		funcName, funcMeta := nonBlockFuncMetadata(name, sig, FuncTypeImpure)

		meta[funcName] = funcMeta
	}
}

func collectBlockFuncs(
	scope *types.Scope,
	funcs map[string]map[string]annotatedFunc,
	meta map[string]FuncMetadata,
) {
	for stubName, annotated := range funcs["block"] {
		implName := annotated.arg

		implObj := scope.Lookup(implName)
		if implObj == nil {
			meta[stubName] = FuncMetadata{Err: fmt.Sprintf(
				"impl function %s not found", implName,
			)}
			continue
		}

		implFunc, ok := implObj.(*types.Func)
		if !ok {
			meta[stubName] = FuncMetadata{Err: fmt.Sprintf(
				"%s is not a function", implName,
			)}
			continue
		}

		name, funcMeta := blockFuncMetadata(
			stubName, annotated.fn, implName, implFunc, funcs,
		)

		meta[name] = funcMeta
	}
}

func collectProgramFuncs(
	scope *types.Scope,
	funcs map[string]map[string]annotatedFunc,
	meta map[string]FuncMetadata,
) {
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}

		if hasDirective(name, funcs) {
			continue
		}

		sig := fn.Type().(*types.Signature)
		funcName, funcMeta := nonBlockFuncMetadata(name, sig, FuncTypeProgram)
		meta[funcName] = funcMeta
	}
}

func nonBlockFuncMetadata(
	name string,
	sig *types.Signature,
	funcType FuncType,
) (string, FuncMetadata) {
	args, ret, argNames, typeArg, errMsg := dupherFuncType(name, sig)
	if errMsg != "" {
		return name, FuncMetadata{Err: errMsg}
	}

	return name, FuncMetadata{
		Args:     args,
		ArgNames: argNames,
		Ret:      ret,
		TypeArg:  typeArg,
		FuncType: funcType,
		ImplName: name,
	}
}

func blockFuncMetadata(
	stubName string,
	stubFunc *types.Func,
	implName string,
	implFunc *types.Func,
	funcs map[string]map[string]annotatedFunc,
) (string, FuncMetadata) {
	stubSig := stubFunc.Type().(*types.Signature)
	implSig := implFunc.Type().(*types.Signature)

	if hasDirective(implName, funcs) {
		return stubName, FuncMetadata{Err: fmt.Sprintf(
			"impl function %s must not have a deepslate pragma",
			implName,
		)}
	}

	args, ret, argNames, typeArg, errMsg := dupherFuncType(
		stubName, stubSig,
	)
	if errMsg != "" {
		return stubName, FuncMetadata{Err: errMsg}
	}

	ctxType, errMsg := contextArg(implName, implSig)
	if errMsg != "" {
		return stubName, FuncMetadata{Err: errMsg}
	}

	errMsg = blockFuncTypeParams(
		stubName, implName, stubSig, implSig,
	)
	if errMsg != "" {
		return stubName, FuncMetadata{Err: errMsg}
	}

	errMsg = blockFuncParams(
		stubName, implName, stubSig, implSig, ctxType, ret,
	)
	if errMsg != "" {
		return stubName, FuncMetadata{Err: errMsg}
	}

	errMsg = blockFuncReturn(implName, implSig)
	if errMsg != "" {
		return stubName, FuncMetadata{Err: errMsg}
	}

	return stubName, FuncMetadata{
		Args:     args,
		ArgNames: argNames,
		Ret:      ret,
		TypeArg:  typeArg,
		FuncType: FuncTypeBlock,
		ImplName: implName,
	}
}

func blockFuncParams(
	stubName string,
	implName string,
	stubSig *types.Signature,
	implSig *types.Signature,
	ctxType types.Type,
	ret []string,
) string {
	implParams := implSig.Params()
	stubParams := stubSig.Params()

	expectedLen := blockFuncParamLen(stubParams, ret)
	if implParams.Len() != expectedLen {
		return fmt.Sprintf(
			"parameter count %d of %s does not match stub %s",
			implParams.Len(), implName, stubName,
		)
	}

	errMsg := lineInt(implName, implParams.At(0))
	if errMsg != "" {
		return errMsg
	}

	for i := 0; i < stubParams.Len(); i++ {
		expected := contextFuncType(ctxType, stubParams.At(i).Type())
		actual := implParams.At(i + 1).Type()

		if expected.String() != actual.String() {
			return fmt.Sprintf(
				"parameter %d of %s does not match stub %s",
				i+1, implName, stubName,
			)
		}
	}

	if len(ret) > 0 {
		expected := contextRetFuncType(ctxType, stubSig.Results())
		actual := implParams.At(implParams.Len() - 1).Type()

		if expected.String() != actual.String() {
			return fmt.Sprintf(
				"ret parameter of %s does not match stub %s",
				implName, stubName,
			)
		}
	}

	return ""
}

func blockFuncTypeParams(
	stubName string,
	implName string,
	stubSig *types.Signature,
	implSig *types.Signature,
) string {
	implTypeParams := implSig.TypeParams()
	stubTypeParams := stubSig.TypeParams()

	if implTypeParams.Len() != stubTypeParams.Len() {
		return fmt.Sprintf(
			"number of type parameters of %s does not match stub %s",
			implName, stubName,
		)
	}

	for i := 0; i < stubTypeParams.Len(); i++ {
		expected := stubTypeParams.At(i).String()
		actual := implTypeParams.At(i).String()

		if expected != actual {
			return fmt.Sprintf(
				"type parameter of %s does not match stub %s",
				implName, stubName,
			)
		}
	}

	return ""
}

func blockFuncParamLen(
	stubParams *types.Tuple,
	ret []string,
) int {
	if len(ret) > 0 {
		return 1 + stubParams.Len() + 1
	}

	return 1 + stubParams.Len()
}

func dupherFuncType(
	name string,
	sig *types.Signature,
) ([]string, []string, []string, string, string) {
	errMsg := funcNoVariadic(name, sig)
	if errMsg != "" {
		return nil, nil, nil, "", errMsg
	}

	typeArg, errMsg := dupherTypeParam(name, sig)
	if errMsg != "" {
		return nil, nil, nil, "", errMsg
	}

	args, errMsg := dupherTypes(sig.Params(), 0, true)
	if errMsg != "" {
		return nil, nil, nil, "", errMsg
	}

	ret, errMsg := dupherTypes(sig.Results(), 0, false)
	if errMsg != "" {
		return nil, nil, nil, "", errMsg
	}

	var argNames []string
	params := sig.Params()
	for i := 0; i < params.Len(); i++ {
		argNames = append(argNames, params.At(i).Name())
	}

	return args, ret, argNames, typeArg, ""
}

func dupherTypeParam(
	name string,
	sig *types.Signature,
) (string, string) {
	typeParams := sig.TypeParams()

	if typeParams == nil || typeParams.Len() == 0 {
		return "", ""
	}

	if typeParams.Len() > 1 {
		return "", fmt.Sprintf(
			"function %s must have at most one type parameter",
			name,
		)
	}

	return typeParams.At(0).Obj().Name(), ""
}

func dupherTypes(
	tuple *types.Tuple,
	start int,
	allowAny bool,
) ([]string, string) {
	var result []string

	for i := start; i < tuple.Len(); i++ {
		typ, errMsg := dupherType(tuple.At(i).Type(), allowAny)
		if errMsg != "" {
			return nil, errMsg
		}

		result = append(result, typ)
	}

	return result, ""
}

func dupherType(t types.Type, allowAny bool) (string, string) {
	t = types.Unalias(t)

	switch typ := t.(type) {
	case *types.Basic:
		if !basicTypes[typ.Name()] {
			return "", fmt.Sprintf(
				"unsupported basic type %s", typ.Name(),
			)
		}

		return typ.Name(), ""

	case *types.Slice:
		elem, errMsg := dupherType(typ.Elem(), allowAny)
		if errMsg != "" {
			return "", errMsg
		}

		return "[]" + elem, ""

	case *types.Map:
		key, errMsg := dupherType(typ.Key(), allowAny)
		if errMsg != "" {
			return "", errMsg
		}

		val, errMsg := dupherType(typ.Elem(), allowAny)
		if errMsg != "" {
			return "", errMsg
		}

		return fmt.Sprintf("map[%s]%s", key, val), ""

	case *types.Named:
		obj := typ.Obj()
		if obj.Pkg() == nil && obj.Name() == "error" {
			return "*string", ""
		}

		if obj.Pkg() != nil &&
			obj.Pkg().Path() == "time" && obj.Name() == "Duration" {
			return "time.Duration", ""
		}

		return obj.Name(), ""

	case *types.Pointer:
		basic, ok := typ.Elem().(*types.Basic)

		if !ok || basic.Name() != "string" {
			return "", fmt.Sprintf(
				"unsupported pointer type *%s", typ.Elem(),
			)
		}

		return "*string", ""
	case *types.Interface:
		if !typ.Empty() {
			return "", fmt.Sprintf(
				"unsupported interface type %s", typ,
			)
		}

		if !allowAny {
			return "", "unexpected type any"
		}

		return "any", ""

	case *types.TypeParam:
		return typ.Obj().Name(), ""

	default:
		return "", fmt.Sprintf(
			"unsupported type %s", t.String(),
		)
	}
}

func funcNoVariadic(name string, sig *types.Signature) string {
	if sig.Variadic() {
		return fmt.Sprintf(
			"function %s must not have variadic parameters", name,
		)
	}

	return ""
}

func lineInt(name string, type_ *types.Var) string {
	basicType, ok := type_.Type().(*types.Basic)
	if ok && basicType.Kind() == types.Int && type_.Name() == "line" {
		return ""
	}

	return fmt.Sprintf("first parameter of %s must be 'line int'", name)
}

func blockFuncReturn(name string, sig *types.Signature) string {
	results := sig.Results()

	if results.Len() != 1 {
		return fmt.Sprintf(
			"block function %s must have exactly one return value",
			name,
		)
	}

	if !fromPkg(results.At(0).Type(), func(n string) bool {
		return strings.HasSuffix(n, "Block")
	}, blockPkgPaths) {
		return fmt.Sprintf("return type of %s must be a Block type", name)
	}

	return ""
}

func contextArg(name string, implSig *types.Signature) (types.Type, string) {
	implParams := implSig.Params()

	if implParams.Len() < 2 {
		return nil, fmt.Sprintf(
			"block function %s must have at least two parameters", name,
		)
	}

	callbackSig, ok := implParams.At(1).Type().(*types.Signature)
	if !ok {
		return nil, fmt.Sprintf(
			"parameter 1 of %s is not a function", name,
		)
	}

	if callbackSig.Params().Len() < 1 {
		return nil, fmt.Sprintf(
			"parameter 1 of %s must have at least one parameter", name,
		)
	}

	ctxType := callbackSig.Params().At(0).Type()

	if !fromPkg(ctxType, func(n string) bool {
		return n == "Context"
	}, contextPkgPaths) {
		return nil, fmt.Sprintf(
			"first parameter of %s must be Context", name,
		)
	}

	return ctxType, ""
}

func fromPkg(type_ types.Type, nameFunc func(string) bool, pkgPaths []string) bool {
	type_ = types.Unalias(type_)

	named, ok := type_.(*types.Named)
	if !ok {
		return false
	}

	obj := named.Obj()
	if obj.Pkg() == nil {
		return false
	}

	if !nameFunc(obj.Name()) {
		return false
	}

	for _, path := range pkgPaths {
		if obj.Pkg().Path() == path {
			return true
		}
	}

	return false
}
