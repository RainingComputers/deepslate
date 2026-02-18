package imports

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

type annotatedFunc struct {
	kind string
	arg  string
	fn   *types.Func
}

func collectDirectives(
	pkg *packages.Package,
) (map[string]map[string]annotatedFunc, error) {
	funcsByName := make(map[string]*types.Func)
	for _, obj := range pkg.TypesInfo.Defs {
		fn, ok := obj.(*types.Func)
		if !ok {
			continue
		}

		funcsByName[fn.Name()] = fn
	}

	result := make(map[string]map[string]annotatedFunc)
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}

			kind, arg, err := parseDirective(fn)
			if err != nil {
				return nil, err
			}

			if kind == "" {
				continue
			}

			if result[kind] == nil {
				result[kind] = make(map[string]annotatedFunc)
			}

			result[kind][fn.Name.Name] = annotatedFunc{
				kind: kind,
				arg:  arg,
				fn:   funcsByName[fn.Name.Name],
			}
		}
	}

	return result, nil
}

func hasDirective(
	implName string,
	funcs map[string]map[string]annotatedFunc,
) bool {
	for _, kindPragmas := range funcs {
		if _, ok := kindPragmas[implName]; ok {
			return true
		}
	}

	return false
}

func parseDirective(fn *ast.FuncDecl) (string, string, error) {
	if fn.Doc == nil {
		return "", "", nil
	}

	var foundKind, foundArg string

	for _, comment := range fn.Doc.List {
		text := strings.TrimSpace(comment.Text)

		if !strings.HasPrefix(text, "//deepslate:") {
			continue
		}

		if foundKind != "" {
			return "", "", &ImportError{
				Message: fmt.Sprintf(
					"function %s has multiple deepslate pragmas",
					fn.Name.Name,
				),
			}
		}

		rest := strings.TrimPrefix(text, "//deepslate:")
		parts := strings.SplitN(rest, " ", 2)
		foundKind = parts[0]

		if len(parts) > 1 {
			foundArg = strings.TrimSpace(parts[1])
		}
	}

	return foundKind, foundArg, nil
}
