package dython_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dython"
)

type parseTestCase struct {
	name        string
	input       string
	want        any
	wantErr     bool
	wantErrMsg  string
	wantErrLine int
	wantErrCol  int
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
		input = wrap(tt.input)
	}

	tokens := dython.Tokenize(input)
	got, err := dython.Parse(tokens, input)

	if tt.wantErr || tt.wantErrMsg != "" {
		if err == nil {
			t.Errorf("expected error but got nil")
			return
		}

		parseErr, ok := err.(*transpilers.ParseError)
		if !ok {
			t.Errorf("expected parse error but got %T", err)
			return
		}

		if tt.wantErrMsg != "" &&
			!strings.Contains(parseErr.Message, tt.wantErrMsg) {
			t.Errorf(
				"error message = %q, want containing %q",
				parseErr.Message,
				tt.wantErrMsg,
			)
		}

		if tt.wantErrLine != 0 && parseErr.Line != tt.wantErrLine {
			t.Errorf("error line = %d, want %d", parseErr.Line, tt.wantErrLine)
		}

		if tt.wantErrCol != 0 && parseErr.Column != tt.wantErrCol {
			t.Errorf("error column = %d, want %d", parseErr.Column, tt.wantErrCol)
		}

		return
	}

	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	var actual any
	if unwrap != nil {
		actual = unwrap(got)
	} else {
		actual = got
	}

	if tt.want != nil && !isEqualWant(actual, tt.want) {
		t.Errorf("got %v, want %v", actual, tt.want)
	}
}

func runTranspilerTest(t *testing.T, tt transpileTestCase) {
	if tt.want != "" {
		validatePythonSyntax(t, tt.want, tt.name+" want")
	}

	tokens := dython.Tokenize(tt.input)
	got_ast, err := dython.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	got, err := dython.Transpile(*got_ast)
	if err != nil {
		t.Fatalf("transpile error = %v", err)
	}

	if got != tt.want {
		t.Errorf("got %v, want %v", got, tt.want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	tokens := dython.Tokenize(tt.input)
	ast, err := dython.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	_, err = dython.Transpile(*ast)
	if err == nil {
		t.Fatalf("expected transpile error but got none")
	}

	transpileErr, ok := err.(*transpilers.TranspileError)
	if !ok {
		t.Fatalf("expected transpile error but got %T: %v", err, err)
	}

	if !strings.Contains(transpileErr.Message, tt.expectedError) {
		t.Errorf(
			"expected error message to contain %q, got %q",
			tt.expectedError,
			transpileErr.Message,
		)
	}
}

func validatePythonSyntax(t *testing.T, code string, testName string) {
	tempFile, err := os.CreateTemp("", "test_*.py")
	if err != nil {
		t.Fatalf("failed to create temp file for %s: %v", testName, err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = tempFile.WriteString(code)
	if err != nil {
		t.Fatalf("failed to write to temp file for %s: %v", testName, err)
	}

	compCmd := exec.Command("python3", "-m", "py_compile", tempFile.Name())
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf("python compilation failed for %s:\n%s", testName, string(compOutput))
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
