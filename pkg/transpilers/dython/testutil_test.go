package dython_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dython"
)

var (
	mypyPath   string
	flake8Path string
)

type parseTestCase struct {
	name  string
	input string
	want  any
}

type parseErrorTestCase struct {
	name          string
	input         string
	expectedError string
	errorLine     int
	errorCol      int
}

type transpileTestCase struct {
	name  string
	input string
	want  string
}

type transpileErrorTestCase struct {
	name          string
	input         string
	expectedError string
}

type testCase interface {
	getName() string
}

func (tc parseTestCase) getName() string          { return tc.name }
func (tc parseErrorTestCase) getName() string     { return tc.name }
func (tc transpileTestCase) getName() string      { return tc.name }
func (tc transpileErrorTestCase) getName() string { return tc.name }

func init() {
	mypyPath = getVenvBinPath("mypy")
	flake8Path = getVenvBinPath("flake8")
}

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(tt.getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

func runParserTest(
	t *testing.T,
	tt parseTestCase,
	wrap func(string) string,
	unwrap func(*dython.ProgramNode) any,
) {
	input := tt.input
	if wrap != nil {
		input = wrap(input)
	}

	tokens := dython.Tokenize(input)
	got, err := dython.Parse(tokens, input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	var actual any
	if unwrap != nil {
		actual = unwrap(got)
	} else {
		actual = got
	}

	if tt.want != nil && !isEqualWantNode(actual, tt.want) {
		t.Errorf("parse result mismatch got %v want %v", actual, tt.want)
	}
}

func runParserErrorTest(t *testing.T, tt parseErrorTestCase) {
	tokens := dython.Tokenize(tt.input)
	_, err := dython.Parse(tokens, tt.input)
	if err == nil {
		t.Fatalf("expected parse error but got nil")
	}

	parseErr, ok := err.(*transpilers.ParseError)
	if !ok {
		t.Fatalf("expected parse error but got %T %v", err, err)
	}

	if !strings.Contains(parseErr.Message, tt.expectedError) {
		t.Errorf(
			"error message mismatch got %q want %q",
			parseErr.Message,
			tt.expectedError,
		)
	}

	if tt.errorLine != 0 && parseErr.Line != tt.errorLine {
		t.Errorf("error line mismatch got %d want %d", parseErr.Line, tt.errorLine)
	}

	if tt.errorCol != 0 && parseErr.Column != tt.errorCol {
		t.Errorf("error column mismatch got %d want %d", parseErr.Column, tt.errorCol)
	}
}

func isEqualWantNode(a, b any) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case transpilers.Node:
		if bv, ok := b.(transpilers.Node); ok {
			return dython.IsEqualNode(av, bv)
		}

	case []dython.StmtNode:
		if bv, ok := b.([]dython.StmtNode); ok {
			if len(av) != len(bv) {
				return false
			}

			for i := range av {
				if !dython.IsEqualNode(av[i], bv[i]) {
					return false
				}
			}

			return true
		}
	}
	return false
}

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	validatePythonSyntax(t, addPreludeImportInput(tt.input), tt.name+" input")

	quotedInput := strconv.Quote(tt.input)
	want := strings.ReplaceAll(tt.want, "<input>", quotedInput)
	validatePythonSyntax(t, addPreludeImportOutput(want), tt.name+" want")

	tokens := dython.Tokenize(tt.input)
	got_ast, err := dython.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	got, err := dython.Transpile(*got_ast, tt.input, mockImportMetadata)
	if err != nil {
		t.Fatalf("transpile error %v", err)
	}

	if got != want {
		t.Errorf("transpile result mismatch got %q want %q", got, want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	tokens := dython.Tokenize(tt.input)
	ast, err := dython.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	_, err = dython.Transpile(*ast, tt.input, mockImportMetadata)
	if err == nil {
		t.Fatalf("expected transpile error but got nil")
	}

	transpileErr, ok := err.(*transpilers.TranspileError)
	if !ok {
		t.Fatalf("expected transpile error but got %T %v", err, err)
	}

	if !strings.Contains(transpileErr.Message, tt.expectedError) {
		t.Errorf(
			"error message mismatch got %q want %q",
			transpileErr.Message,
			tt.expectedError,
		)
	}
}

func addPreludeImportOutput(code string) string {
	return "from deepslate.prelude import *\n" +
		"from deepslate import dpslio, pure, impure\n" +
		code + testStubs()
}

func addPreludeImportInput(code string) string {
	return "from deepslate.prelude import *\n" +
		"from deepslate import dpslio, pure, impure\n\n\n" +
		testStubs() +
		"async def child_a() -> None:\n    pass\n\n\n" +
		"async def child_b() -> None:\n    pass\n\n\n" +
		code
}

func testStubs() string {
	return "" +
		"@pure\ndef pure_add(a: int, b: int) -> int:\n    return a + b\n\n\n" +
		"@impure\ndef impure_log(msg: str) -> None:\n    pass\n\n\n" +
		"@impure\ndef impure_read(path: str) -> str:\n    return path\n\n\n" +
		"async def child_ret() -> int:\n    return 0\n\n\n"
}

func mockImportMetadata(
	funcName string,
) (transpilers.FuncMetadataOptional, error) {
	ok := func(meta transpilers.FuncMetadata) (transpilers.FuncMetadataOptional, error) {
		return transpilers.FuncMetadataOptional{
			Ok: true, Metadata: meta,
		}, nil
	}

	switch funcName {
	case "http_listen":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str", "str"},
			Ret:      []string{"bytes"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "http_request":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str", "str", "dict[str, str]", "bytes"},
			Ret:      []string{"bytes"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "sleep":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"float"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "json_marshal":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"any"},
			Ret:      []string{"bytes"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "json_unmarshal":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"bytes"},
			Ret:      []string{"T"},
			TypeArg:  "T",
			FuncType: transpilers.FuncTypeBlock,
		})
	case "http_listen_excl":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str", "str"},
			Ret:      []string{"ds.HttpListenExclHandle"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "http_listen_with_timeout":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str", "str", "float"},
			Ret:      []string{"bytes"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "http_listen_excl_with_timeout":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str", "str", "float"},
			Ret:      []string{"ds.HttpListenExclHandle"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "body":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"ds.HttpListenExclHandle"},
			Ret:      []string{"bytes"},
			FuncType: transpilers.FuncTypePure,
		})
	case "writer":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"ds.HttpListenExclHandle"},
			Ret:      []string{"ds.WriteRespFuncRef"},
			FuncType: transpilers.FuncTypePure,
		})
	case "child_a":
		return ok(transpilers.FuncMetadata{
			FuncType: transpilers.FuncTypeProgram,
		})
	case "child_b":
		return ok(transpilers.FuncMetadata{
			FuncType: transpilers.FuncTypeProgram,
		})
	case "pure_add":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"int", "int"},
			Ret:      []string{"int"},
			FuncType: transpilers.FuncTypePure,
		})
	case "impure_log":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str"},
			FuncType: transpilers.FuncTypeImpure,
		})
	case "impure_read":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"str"},
			Ret:      []string{"str"},
			FuncType: transpilers.FuncTypeImpure,
		})
	case "child_ret":
		return ok(transpilers.FuncMetadata{
			Ret:      []string{"int"},
			FuncType: transpilers.FuncTypeProgram,
			ImplName: "child_ret",
		})
	case "multi_ret":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"int"},
			Ret:      []string{"int", "str"},
			FuncType: transpilers.FuncTypeBlock,
		})
	case "needs_type_param":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"bytes"},
			Ret:      []string{"T"},
			TypeArg:  "T",
			FuncType: transpilers.FuncTypePure,
		})
	case "no_type_param":
		return ok(transpilers.FuncMetadata{
			Args:     []string{"int"},
			Ret:      []string{"int"},
			FuncType: transpilers.FuncTypePure,
		})
	case "broken_func":
		return ok(transpilers.FuncMetadata{
			Err: "broken_func is deprecated",
		})
	default:
		return transpilers.FuncMetadataOptional{Ok: false}, nil
	}
}

func validatePythonSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.py")
	if err != nil {
		t.Fatalf("failed to create temp file for %s %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = tempFile.WriteString(code)
	if err != nil {
		t.Fatalf("failed to write to temp file for %s %v", testName, err)
	}

	compCmd := exec.Command("python3", "-m", "py_compile", tempFile.Name())
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf("python compilation failed for %s:\n%s", testName, string(compOutput))
	}

	mypyCmd := exec.Command(mypyPath, tempFile.Name())
	mypyCmd.Env = append(os.Environ(), "MYPYPATH=../../runtimes/dython")
	mypyOutput, err := mypyCmd.CombinedOutput()
	if err != nil {
		t.Errorf("mypy validation failed for %s:\n%s", testName, string(mypyOutput))
	}

	flake8Cmd := exec.Command(
		flake8Path,
		"--ignore=E501,E302,E128,W391,F841,F403,F401,F405",
		tempFile.Name(),
	)
	flake8Output, err := flake8Cmd.CombinedOutput()
	if err != nil {
		t.Errorf("flake8 validation failed for %s:\n%s", testName, string(flake8Output))
	}

	pycacheDir := filepath.Join(filepath.Dir(tempFile.Name()), "__pycache__")
	os.RemoveAll(pycacheDir)
}

func getVenvBinPath(tool string) string {
	dir, _ := os.Getwd()
	for {
		venvPath := filepath.Join(dir, ".venv", "bin", tool)
		if _, err := os.Stat(venvPath); err == nil {
			return venvPath
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return ""
}
