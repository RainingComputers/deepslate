package py_test

import (
	"strings"
	"testing"

	py "github.com/RainingComputers/dupher/pkg/py"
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

func runTestTable[T testCase](t *testing.T, tests []T, testFunc func(*testing.T, T)) {
	for _, tt := range tests {
		t.Run(tt.getName(), func(t *testing.T) {
			testFunc(t, tt)
		})
	}
}

type testCase interface {
	getName() string
}

func (tc parseTestCase) getName() string { return tc.name }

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

		if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
			t.Errorf(
				"error message = %q, want containing %q",
				err.Error(),
				tt.wantErrMsg,
			)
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

func isEqualWant(a, b any) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case py.Node:
		if bv, ok := b.(py.Node); ok {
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
