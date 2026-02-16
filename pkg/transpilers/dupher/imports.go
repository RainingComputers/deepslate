package dupher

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

type FuncMetadata struct {
	Args         []string
	Ret          []string
	TypeArg      string
	Err          error
	ReturnsBlock bool
}

type ImportMetadata struct {
	Funcs map[string]FuncMetadata
}

func loadImports(
	importDecls []ImportDeclNode, dir string,
) (map[string]ImportMetadata, error) {
	specs, err := specList(importDecls)
	if err != nil {
		return nil, err
	}

	pkgMap, err := loadPackages(specs, dir)
	if err != nil {
		return nil, err
	}

	result := make(map[string]ImportMetadata)
	for _, spec := range specs {
		pkg, ok := pkgMap[spec.Path]
		if !ok {
			return nil, &transpilers.TranspileError{
				Message: fmt.Sprintf("package %s not found", spec.Path),
				Node:    &spec,
			}
		}

		meta, err := importMetadata(spec, pkg)
		if err != nil {
			return nil, err
		}

		result[packageName(spec.Path)] = meta
	}

	return result, nil
}

func specList(
	importDecls []ImportDeclNode,
) ([]ImportSpecNode, error) {
	var specs []ImportSpecNode
	for _, importDecl := range importDecls {
		for _, spec := range importDecl.Specs {
			if spec.Path == "github.com/RainingComputers/deepslate/pkg" {
				return nil, &transpilers.TranspileError{
					Message: "direct import of runtime package is not allowed",
					Node:    &spec,
				}
			}

			specs = append(specs, spec)
		}
	}

	return specs, nil
}

func loadPackages(
	specs []ImportSpecNode, dir string,
) (map[string]*packages.Package, error) {
	paths := make([]string, len(specs))
	for i, spec := range specs {
		paths[i] = spec.Path
	}

	cfg := &packages.Config{
		Mode: packages.NeedTypes | packages.NeedTypesInfo,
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

	return pkgMap, nil
}

func packageName(importPath string) string {
	return path.Base(strings.Trim(importPath, "\""))
}

func importMetadata(
	spec ImportSpecNode,
	pkg *packages.Package,
) (ImportMetadata, error) {
	if len(pkg.Errors) > 0 {
		return ImportMetadata{}, &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"errors loading package %s: %v", spec.Path, pkg.Errors[0],
			),
			Node: &spec,
		}
	}

	if pkg.Types == nil || pkg.TypesInfo == nil {
		return ImportMetadata{}, &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"type information not available for package %s", spec.Path,
			),
			Node: &spec,
		}
	}

	scope := pkg.Types.Scope()
	allFuncs := collectFuncs(pkg)

	funcMeta := make(map[string]FuncMetadata)
	seen := make(map[string]bool)

	blockFuncs(&spec, scope, allFuncs, funcMeta, seen)
	nonBlockFuncs(&spec, allFuncs, funcMeta, seen)

	return ImportMetadata{Funcs: funcMeta}, nil
}

func collectFuncs(pkg *packages.Package) []*types.Func {
	var funcs []*types.Func

	for _, obj := range pkg.TypesInfo.Defs {
		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}

		funcs = append(funcs, fn)
	}

	return funcs
}

func blockFuncs(
	node *ImportSpecNode,
	scope *types.Scope,
	funcs []*types.Func,
	meta map[string]FuncMetadata,
	seen map[string]bool,
) {
	for _, fn := range funcs {
		name := fn.Name()

		if !strings.HasSuffix(name, "Impl") {
			continue
		}

		sig := fn.Type().(*types.Signature)
		results := sig.Results()

		if results.Len() != 1 {
			continue
		}

		if !blockType(results.At(0).Type()) {
			continue
		}

		stubName, funcMeta := blockFuncMetadata(node, scope, name, sig)
		meta[stubName] = funcMeta
		seen[name] = true
		seen[stubName] = true
	}
}

func nonBlockFuncs(
	node *ImportSpecNode,
	funcs []*types.Func,
	meta map[string]FuncMetadata,
	seen map[string]bool,
) {
	for _, fn := range funcs {
		name := fn.Name()

		if seen[name] {
			continue
		}

		sig := fn.Type().(*types.Signature)
		stubName, funcMeta := nonBlockFuncMetadata(node, name, sig)
		meta[stubName] = funcMeta
	}
}

func nonBlockFuncMetadata(
	node *ImportSpecNode,
	name string,
	sig *types.Signature,
) (string, FuncMetadata) {
	stubName := strings.TrimSuffix(name, "Impl")

	args, err := dupherTypeTuple(node, sig.Params(), 0)
	if err != nil {
		return stubName, FuncMetadata{Err: err}
	}

	ret, err := dupherTypeTuple(node, sig.Results(), 0)
	if err != nil {
		return stubName, FuncMetadata{Err: err}
	}

	typeArg, err := typeParam(node, name, sig)
	if err != nil {
		return stubName, FuncMetadata{Err: err}
	}

	return stubName, FuncMetadata{
		Args:         args,
		Ret:          ret,
		TypeArg:      typeArg,
		ReturnsBlock: false,
	}
}

func blockFuncMetadata(
	node *ImportSpecNode,
	scope *types.Scope,
	name string,
	sig *types.Signature,
) (string, FuncMetadata) {
	stubName := strings.TrimSuffix(name, "Impl")
	params := sig.Params()

	if params.Len() < 1 {
		return stubName, FuncMetadata{Err: &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"block function %s must have at least one parameter",
				name,
			),
			Node: node,
		}}
	}

	if !lineParam(params.At(0)) {
		return stubName, FuncMetadata{Err: &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"first parameter of %s must be 'line int'",
				name,
			),
			Node: node,
		}}
	}

	var args []string
	var ret []string

	for i := 1; i < params.Len(); i++ {
		param := params.At(i)

		funcSig, ok := param.Type().(*types.Signature)
		if !ok {
			return stubName, FuncMetadata{Err: &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"parameter %s of %s is not a function",
					param.Name(), name,
				),
				Node: node,
			}}
		}

		if param.Name() == "ret" {
			if i != params.Len()-1 {
				return stubName, FuncMetadata{Err: &transpilers.TranspileError{
					Message: fmt.Sprintf(
						"ret parameter of %s must be the last parameter",
						name,
					),
					Node: node,
				}}
			}

			retTypes, err := retCallbackTypes(node, name, funcSig)
			if err != nil {
				return stubName, FuncMetadata{Err: err}
			}

			ret = retTypes
			continue
		}

		argType, err := argCallbackType(node, name, param, funcSig)
		if err != nil {
			return stubName, FuncMetadata{Err: err}
		}

		args = append(args, argType)
	}

	typeArg, err := typeParam(node, name, sig)
	if err != nil {
		return stubName, FuncMetadata{Err: err}
	}

	meta := FuncMetadata{Args: args, Ret: ret, TypeArg: typeArg, ReturnsBlock: true}

	if err := validateBlockFuncStub(node, scope, stubName, meta); err != nil {
		return stubName, FuncMetadata{Err: err}
	}

	return stubName, meta
}

func typeParam(
	node *ImportSpecNode,
	name string,
	sig *types.Signature,
) (string, error) {
	typeParams := sig.TypeParams()

	if typeParams == nil || typeParams.Len() == 0 {
		return "", nil
	}

	if typeParams.Len() > 1 {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"function %s must have at most one type parameter",
				name,
			),
			Node: node,
		}
	}

	return typeParams.At(0).Obj().Name(), nil
}

func retCallbackTypes(
	node *ImportSpecNode,
	name string,
	funcSig *types.Signature,
) ([]string, error) {
	funcParams := funcSig.Params()

	if funcParams.Len() < 2 {
		return nil, &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"parameter ret of %s must have at least two parameters",
				name,
			),
			Node: node,
		}
	}

	if !contextType(funcParams.At(0).Type()) {
		return nil, &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"first parameter of ret on %s must be Context",
				name,
			),
			Node: node,
		}
	}

	return dupherTypeTuple(node, funcParams, 1)
}

func argCallbackType(
	node *ImportSpecNode,
	name string,
	param *types.Var,
	funcSig *types.Signature,
) (string, error) {
	funcParams := funcSig.Params()

	if funcParams.Len() != 1 {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"parameter %s of %s must have exactly one parameter",
				param.Name(), name,
			),
			Node: node,
		}
	}

	if !contextType(funcParams.At(0).Type()) {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"first parameter of %s on %s must be Context",
				param.Name(), name,
			),
			Node: node,
		}
	}

	results := funcSig.Results()
	if results.Len() != 1 {
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"parameter %s of %s must have exactly one return value",
				param.Name(), name,
			),
			Node: node,
		}
	}

	return dupherType(node, results.At(0).Type())
}

func validateBlockFuncStub(
	node *ImportSpecNode,
	scope *types.Scope,
	stubName string,
	meta FuncMetadata,
) error {
	stubObj := scope.Lookup(stubName)
	if stubObj == nil {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("stub function %s not found", stubName),
			Node:    node,
		}
	}

	stubFunc, ok := stubObj.(*types.Func)
	if !ok {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf("%s is not a function", stubName),
			Node:    node,
		}
	}

	stubSig := stubFunc.Type().(*types.Signature)

	err := validateStubTypes(
		node, stubName, "param", stubSig.Params(), meta.Args,
	)
	if err != nil {
		return err
	}

	return validateStubTypes(
		node, stubName, "return", stubSig.Results(), meta.Ret,
	)
}

func validateStubTypes(
	node *ImportSpecNode,
	stubName string,
	label string,
	tuple *types.Tuple,
	expected []string,
) error {
	if tuple.Len() != len(expected) {
		return &transpilers.TranspileError{
			Message: fmt.Sprintf(
				"%s count %d on stub %s does not match expected count %d",
				label, tuple.Len(), stubName, len(expected),
			),
			Node: node,
		}
	}

	for i := 0; i < tuple.Len(); i++ {
		got, err := dupherType(node, tuple.At(i).Type())
		if err != nil {
			return err
		}

		want := expected[i]
		if got != want {
			return &transpilers.TranspileError{
				Message: fmt.Sprintf(
					"type %s on %s %d of stub %s does not match expected type %s",
					got, label, i+1, stubName, want,
				),
				Node: node,
			}
		}
	}

	return nil
}

func dupherTypeTuple(
	node *ImportSpecNode,
	tuple *types.Tuple,
	start int,
) ([]string, error) {
	var result []string

	for i := start; i < tuple.Len(); i++ {
		typ, err := dupherType(node, tuple.At(i).Type())
		if err != nil {
			return nil, err
		}

		result = append(result, typ)
	}

	return result, nil
}

func dupherType(node *ImportSpecNode, t types.Type) (string, error) {
	t = types.Unalias(t)

	switch typ := t.(type) {
	case *types.Basic:
		if !basicTypes[typ.Name()] {
			return "", &transpilers.TranspileError{
				Message: fmt.Sprintf("unsupported basic type %s", typ.Name()),
				Node:    node,
			}
		}

		return typ.Name(), nil

	case *types.Slice:
		elem, err := dupherType(node, typ.Elem())
		if err != nil {
			return "", err
		}

		return "[]" + elem, nil

	case *types.Map:
		key, err := dupherType(node, typ.Key())
		if err != nil {
			return "", err
		}

		val, err := dupherType(node, typ.Elem())
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("map[%s]%s", key, val), nil

	case *types.Named:
		obj := typ.Obj()
		if obj.Pkg() == nil && obj.Name() == "error" {
			return "*string", nil
		}

		if obj.Pkg() != nil &&
			obj.Pkg().Path() == "time" && obj.Name() == "Duration" {
			return "time.Duration", nil
		}

		return obj.Name(), nil

	case *types.Pointer:
		basic, ok := typ.Elem().(*types.Basic)

		if !ok || basic.Name() != "string" {
			return "", &transpilers.TranspileError{
				Message: fmt.Sprintf("unsupported pointer type *%s", typ.Elem()),
				Node:    node,
			}
		}

		return "*string", nil
	case *types.Interface:
		if !typ.Empty() {
			return "", &transpilers.TranspileError{
				Message: fmt.Sprintf("unsupported interface type %s", typ),
				Node:    node,
			}
		}

		return "any", nil

	case *types.TypeParam:
		return typ.Obj().Name(), nil

	default:
		return "", &transpilers.TranspileError{
			Message: fmt.Sprintf("unsupported type %s", t.String()),
			Node:    node,
		}
	}
}

func lineParam(v *types.Var) bool {
	basicType, ok := v.Type().(*types.Basic)
	return ok && basicType.Kind() == types.Int && v.Name() == "line"
}

func contextType(t types.Type) bool {
	return fromPkg(t, func(name string) bool {
		return name == "Context"
	}, contextPkgPaths)
}

func blockType(t types.Type) bool {
	return fromPkg(t, func(name string) bool {
		return strings.HasSuffix(name, "Block")
	}, blockPkgPaths)
}

func fromPkg(t types.Type, nameFunc func(string) bool, pkgPaths []string) bool {
	t = types.Unalias(t)

	named, ok := t.(*types.Named)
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
