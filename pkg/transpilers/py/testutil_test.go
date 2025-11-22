package py_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/py"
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
	unwrap func(*py.ProgramNode) any,
) {
	input := tt.input
	if wrap != nil {
		input = wrap(tt.input)
	}

	tokens := py.Tokenize(input)
	got, err := py.Parse(tokens, input)

	if tt.wantErr || tt.wantErrMsg != "" {
		if err == nil {
			t.Errorf("expected error but got nil")
			return
		}

		parseErr, ok := err.(*transpilers.ParseError)
		if !ok {
			t.Errorf("expected ParseError, got %T", err)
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
		validatePythonSyntax(t, addStub(tt.want, stubOutput()), tt.name+" want")
	}

	tokens := py.Tokenize(tt.input)
	got_ast, err := py.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	got, err := py.Transpile(*got_ast)
	if err != nil {
		t.Fatalf("transpile error = %v", err)
	}

	if got != tt.want {
		t.Errorf("got %v, want %v", got, tt.want)
	}
}

func runTranspilerErrorTest(t *testing.T, tt transpileErrorTestCase) {
	tokens := py.Tokenize(tt.input)
	ast, err := py.Parse(tokens, tt.input)
	if err != nil {
		t.Fatalf("parse error = %v", err)
	}

	_, err = py.Transpile(*ast)
	if err == nil {
		t.Fatalf("expected transpile error but got none")
	}

	transpileErr, ok := err.(*transpilers.TranspileError)
	if !ok {
		t.Fatalf("expected TranspileError but got %T: %v", err, err)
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

	tempFile.Close()

	compCmd := exec.Command("python3", "-m", "py_compile", tempFile.Name())
	compOutput, err := compCmd.CombinedOutput()
	if err != nil {
		t.Errorf(
			"python compilation failed for %s:\n%s",
			testName,
			string(compOutput),
		)
	}

	pycacheDir := filepath.Join(filepath.Dir(tempFile.Name()), "__pycache__")
	os.RemoveAll(pycacheDir)
}

func addStub(code string, stub string) string {
	if strings.Contains(code, "from deepslate") {
		return strings.Replace(code, "\n", "\n"+stub, 1)
	} else {
		return stub + code
	}
}

func stubOutput() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	root := filepath.Dir(filepath.Dir(wd))

	blocksPath := filepath.Join(root, "deepslate/blocks.py")
	data, err := os.ReadFile(blocksPath)
	if err != nil {
		return "\nimport sys\nsys.path.insert(0, '" + root + "')\n\n"
	}

	content := string(data)
	return "\n" + content + "\n\n"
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
			return py.IsEqualNode(av, bv)
		}

	case []py.StmtNode:
		if bv, ok := b.([]py.StmtNode); ok {
			if len(av) != len(bv) {
				return false
			}

			for i := range av {
				if !py.IsEqualNode(av[i], bv[i]) {
					return false
				}
			}

			return true
		}
	}
	return false
}
