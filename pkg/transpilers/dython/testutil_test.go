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

	if tt.want != nil && !isEqualWant(actual, tt.want) {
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

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	validatePythonSyntax(t, addStub(tt.input), tt.name+" input")

	quotedInput := strconv.Quote(tt.input)
	want := strings.ReplaceAll(tt.want, "<input>", quotedInput)
	validatePythonSyntax(t, want, tt.name+" want")

	tokens := dython.Tokenize(tt.input)
	got_ast, err := dython.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error %v", err)
	}

	got, err := dython.Transpile(*got_ast, tt.input)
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

	_, err = dython.Transpile(*ast, tt.input)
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

func addStub(code string) string {
	data, err := os.ReadFile("../../runtimes/dython/deepslate/stdlib.py")
	if err != nil {
		panic(err)
	}

	stubContent := string(data)

	return stubContent + "\n" + code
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
		"--ignore=E501,E302,E128,W391,F841",
		tempFile.Name(),
	)
	flake8Output, err := flake8Cmd.CombinedOutput()
	if err != nil {
		t.Errorf("flake8 validation failed for %s:\n%s", testName, string(flake8Output))
	}

	pycacheDir := filepath.Join(filepath.Dir(tempFile.Name()), "__pycache__")
	os.RemoveAll(pycacheDir)
}

func isEqualWant(a, b any) bool {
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
func getVenvBinPath(tool string) string {
	venvPath := ".venv/bin/" + tool
	if _, err := os.Stat(venvPath); err == nil {
		return venvPath
	}

	cmd := exec.Command("poetry", "env", "info", "-p")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	venvRoot := strings.TrimSpace(string(output))
	return filepath.Join(venvRoot, "bin", tool)
}

func init() {
	mypyPath = getVenvBinPath("mypy")
	flake8Path = getVenvBinPath("flake8")
}
