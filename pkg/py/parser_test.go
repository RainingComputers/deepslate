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

func TestFuncDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "function with no params and no return",
			input: `def foo():
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.AssignStmtNode{
									Lhs: "x",
									Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "function with params and return type",
			input: `def add(x: int, y: int) -> int:
    return x`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "add",
						Params: []py.ParamNode{
							{Name: "x", Type: &py.BasicTypeNode{Name: "int"}},
							{Name: "y", Type: &py.BasicTypeNode{Name: "int"}},
						},
						Result: &py.BasicTypeNode{Name: "int"},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.ReturnStmtNode{Result: &py.IdentNode{Name: "x"}},
							},
						},
					},
				},
			},
		},
		{
			name: "async function",
			input: `async def process() -> int:
    return 42`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name:   "process",
						Async:  true,
						Result: &py.BasicTypeNode{Name: "int"},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.ReturnStmtNode{
									Result: &py.BasicLitNode{Kind: py.LIT_INT, Value: "42"},
								},
							},
						},
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestTypes(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "list type",
			input: `def foo(items: list[int]) -> list[str]:
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "foo",
						Params: []py.ParamNode{
							{
								Name: "items",
								Type: &py.ListTypeNode{
									Elem: &py.BasicTypeNode{Name: "int"},
								},
							},
						},
						Result: &py.ListTypeNode{
							Elem: &py.BasicTypeNode{Name: "str"},
						},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.AssignStmtNode{
									Lhs: "x",
									Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "tuple type",
			input: `def foo() -> tuple[int, str]:
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "foo",
						Result: &py.TupleTypeNode{
							Types: []py.TypeNode{
								&py.BasicTypeNode{Name: "int"},
								&py.BasicTypeNode{Name: "str"},
							},
						},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.AssignStmtNode{
									Lhs: "x",
									Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "queue type",
			input: `def foo() -> Queue[int]:
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "foo",
						Result: &py.QueueTypeNode{
							Elem: &py.BasicTypeNode{Name: "int"},
						},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.AssignStmtNode{
									Lhs: "x",
									Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
							},
						},
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestStatements(t *testing.T) {
	wrapStmt := func(input string) string {
		return "def test():\n    " + strings.ReplaceAll(input, "\n", "\n    ")
	}

	unwrapStmt := func(prog *py.ProgramNode) interface{} {
		return prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "variable declaration",
			input: "x: int",
			want: []py.StmtNode{
				&py.VarDeclNode{
					Name: "x",
					Type: &py.BasicTypeNode{Name: "int"},
				},
			},
		},
		{
			name:  "variable declaration with init",
			input: "x: int = 5",
			want: []py.StmtNode{
				&py.VarDeclNode{
					Name: "x",
					Type: &py.BasicTypeNode{Name: "int"},
					Init: &py.BasicLitNode{Kind: py.LIT_INT, Value: "5"},
				},
			},
		},
		{
			name:  "assignment",
			input: "x = 10",
			want: []py.StmtNode{
				&py.AssignStmtNode{
					Lhs: "x",
					Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "10"},
				},
			},
		},
		{
			name:  "tuple assignment",
			input: "x, y = foo()",
			want: []py.StmtNode{
				&py.AssignTupleStmtNode{
					Lhs: []string{"x", "y"},
					Rhs: &py.CallExprNode{Fun: "foo", Args: nil},
				},
			},
		},
		{
			name:  "if statement",
			input: "if x > 0:\n    y = 1",
			want: []py.StmtNode{
				&py.IfStmtNode{
					Cond: &py.BinaryExprNode{
						X:  &py.IdentNode{Name: "x"},
						Op: ">",
						Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "0"},
					},
					Then: py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "y",
								Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
							},
						},
					},
				},
			},
		},
		{
			name:  "if-else statement",
			input: "if x > 0:\n    y = 1\nelse:\n    y = 2",
			want: []py.StmtNode{
				&py.IfStmtNode{
					Cond: &py.BinaryExprNode{
						X:  &py.IdentNode{Name: "x"},
						Op: ">",
						Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "0"},
					},
					Then: py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "y",
								Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
							},
						},
					},
					Else: &py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "y",
								Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
							},
						},
					},
				},
			},
		},
		{
			name:  "while loop",
			input: "while x < 10:\n    x = x + 1",
			want: []py.StmtNode{
				&py.WhileStmtNode{
					Cond: &py.BinaryExprNode{
						X:  &py.IdentNode{Name: "x"},
						Op: "<",
						Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "10"},
					},
					Body: py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "x",
								Rhs: &py.BinaryExprNode{
									X:  &py.IdentNode{Name: "x"},
									Op: "+",
									Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
							},
						},
					},
				},
			},
		},
		{
			name:  "for loop",
			input: "for i in items:\n    x = i",
			want: []py.StmtNode{
				&py.ForStmtNode{
					Key:  "i",
					Iter: &py.IdentNode{Name: "items"},
					Body: py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "x",
								Rhs: &py.IdentNode{Name: "i"},
							},
						},
					},
				},
			},
		},
		{
			name:  "for loop with enumerate",
			input: "for i, v in enumerate(items):\n    x = v",
			want: []py.StmtNode{
				&py.ForStmtNode{
					Key: "i",
					Value: func() *string {
						s := "v"
						return &s
					}(),
					Iter: &py.IdentNode{Name: "items"},
					Body: py.BlockNode{
						Stmts: []py.StmtNode{
							&py.AssignStmtNode{
								Lhs: "x",
								Rhs: &py.IdentNode{Name: "v"},
							},
						},
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
	})
}

func TestExpressions(t *testing.T) {
	wrapExpr := func(input string) string {
		return "def test():\n    x = " + input
	}

	unwrapExpr := func(prog *py.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
		return stmts[0].(*py.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "integer literal",
			input: "42",
			want:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "42"},
		},
		{
			name:  "float literal",
			input: "3.14",
			want:  &py.BasicLitNode{Kind: py.LIT_FLOAT, Value: "3.14"},
		},
		{
			name:  "string literal",
			input: `"hello"`,
			want:  &py.BasicLitNode{Kind: py.LIT_STRING, Value: "hello"},
		},
		{
			name:  "True literal",
			input: "True",
			want:  &py.BasicLitNode{Kind: py.LIT_BOOL, Value: "True"},
		},
		{
			name:  "False literal",
			input: "False",
			want:  &py.BasicLitNode{Kind: py.LIT_BOOL, Value: "False"},
		},
		{
			name:  "addition",
			input: "1 + 2",
			want: &py.BinaryExprNode{
				X:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
				Op: "+",
				Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
			},
		},
		{
			name:  "logical or",
			input: "a or b",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "a"},
				Op: "or",
				Y:  &py.IdentNode{Name: "b"},
			},
		},
		{
			name:  "logical and",
			input: "a and b",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "a"},
				Op: "and",
				Y:  &py.IdentNode{Name: "b"},
			},
		},
		{
			name:  "not expression",
			input: "not x",
			want: &py.UnaryExprNode{
				Op: "not",
				X:  &py.IdentNode{Name: "x"},
			},
		},
		{
			name:  "function call",
			input: "foo(1, 2)",
			want: &py.CallExprNode{
				Fun: "foo",
				Args: []py.ExprNode{
					&py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
					&py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
				},
			},
		},
		{
			name:  "list literal",
			input: "[1, 2, 3]",
			want: &py.ListLiteralNode{
				Elems: []py.ExprNode{
					&py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
					&py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
					&py.BasicLitNode{Kind: py.LIT_INT, Value: "3"},
				},
			},
		},
		{
			name:  "empty list",
			input: "[]",
			want:  &py.ListLiteralNode{Elems: nil},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
	})
}

func TestAsyncAwait(t *testing.T) {
	wrapStmt := func(input string) string {
		return "async def test():\n    " + strings.ReplaceAll(input, "\n", "\n    ")
	}

	unwrapStmt := func(prog *py.ProgramNode) interface{} {
		return prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "create task",
			input: "dpslio.create_task(worker())",
			want: []py.StmtNode{
				&py.CreateTaskStmtNode{
					Call: py.CallExprNode{Fun: "worker", Args: nil},
				},
			},
		},
		{
			name:  "queue put",
			input: "await q.put(5)",
			want: []py.StmtNode{
				&py.QueuePutStmtNode{
					Queue: "q",
					Value: &py.BasicLitNode{Kind: py.LIT_INT, Value: "5"},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
	})
}

func TestMatch(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "match statement",
			input: `def test():
    match x:
        case 1:
            y = 1
        case 2:
            y = 2
        case _:
            y = 0`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "test",
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.MatchStmtNode{
									Expr: &py.IdentNode{Name: "x"},
									Cases: []py.CaseClauseNode{
										{
											Pattern: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
												},
											},
										},
										{
											Pattern: &py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "2"},
												},
											},
										},
										{
											Default: true,
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "0"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestQueueOperations(t *testing.T) {
	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + input
	}

	unwrapExpr := func(prog *py.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
		return stmts[0].(*py.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "queue creation",
			input: "dpslio.Queue[int]()",
			want: &py.QueueExprNode{
				Type: &py.BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "queue creation with size",
			input: "dpslio.Queue[str](10)",
			want: &py.QueueExprNode{
				Type: &py.BasicTypeNode{Name: "str"},
				Size: &py.BasicLitNode{Kind: py.LIT_INT, Value: "10"},
			},
		},
		{
			name:  "queue get",
			input: "await q.get()",
			want: &py.QueueGetNode{
				Queue: "q",
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
	})
}

func TestJsonOperations(t *testing.T) {
	wrapExpr := func(input string) string {
		return "def test():\n    x = " + input
	}

	unwrapExpr := func(prog *py.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
		return stmts[0].(*py.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "json marshal",
			input: "JsonMarshal(data)",
			want: &py.JsonMarshalNode{
				Value: &py.IdentNode{Name: "data"},
			},
		},
		{
			name:  "json unmarshal",
			input: "JsonUnmarshal[int](data)",
			want: &py.JsonUnmarshalNode{
				TargetType: &py.BasicTypeNode{Name: "int"},
				Data:       &py.IdentNode{Name: "data"},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
	})
}

func TestParseErrors(t *testing.T) {
	tests := []parseTestCase{
		{
			name:       "missing colon after function",
			input:      "def foo()\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected ':'",
		},
		{
			name:       "missing indent after colon",
			input:      "def foo():\nx = 1",
			wantErr:    true,
			wantErrMsg: "expected 'INDENT'",
		},
		{
			name:       "unexpected token",
			input:      "def foo():\n    @invalid",
			wantErr:    true,
			wantErrMsg: "unexpected token",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}
