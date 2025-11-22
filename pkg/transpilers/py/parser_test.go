package py_test

import (
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers/py"
)

func TestFuncDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "function with no params and no return",
			input: `async def foo():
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
			input: `async def add(x: int, y: int) -> int:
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
						Result: &py.BasicTypeNode{Name: "int"},
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.ReturnStmtNode{
									Result: &py.BasicLitNode{
										Kind:  py.LIT_INT,
										Value: "42",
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

func TestStatements(t *testing.T) {
	wrapStmt := func(input string) string {
		return "async def test():\n    " + strings.ReplaceAll(input, "\n", "\n    ")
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
			name:  "if-elif statement",
			input: "if x > 0:\n    y = 1\nelif x < 0:\n    y = 2",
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
							&py.IfStmtNode{
								Cond: &py.BinaryExprNode{
									X:  &py.IdentNode{Name: "x"},
									Op: "<",
									Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "0"},
								},
								Then: py.BlockNode{
									Stmts: []py.StmtNode{
										&py.AssignStmtNode{
											Lhs: "y",
											Rhs: &py.BasicLitNode{
												Kind:  py.LIT_INT,
												Value: "2",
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
		{
			name:  "if-elif-else statement",
			input: "if x > 0:\n    y = 1\nelif x < 0:\n    y = 2\nelse:\n    y = 3",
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
							&py.IfStmtNode{
								Cond: &py.BinaryExprNode{
									X:  &py.IdentNode{Name: "x"},
									Op: "<",
									Y:  &py.BasicLitNode{Kind: py.LIT_INT, Value: "0"},
								},
								Then: py.BlockNode{
									Stmts: []py.StmtNode{
										&py.AssignStmtNode{
											Lhs: "y",
											Rhs: &py.BasicLitNode{
												Kind:  py.LIT_INT,
												Value: "2",
											},
										},
									},
								},
								Else: &py.BlockNode{
									Stmts: []py.StmtNode{
										&py.AssignStmtNode{
											Lhs: "y",
											Rhs: &py.BasicLitNode{
												Kind:  py.LIT_INT,
												Value: "3",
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
		{
			name:  "return without value",
			input: "return",
			want: []py.StmtNode{
				&py.ReturnStmtNode{
					Result: nil,
				},
			},
		},
		{
			name:  "return tuple",
			input: "return x, y, z",
			want: []py.StmtNode{
				&py.ReturnTupleStmtNode{
					Results: []py.ExprNode{
						&py.IdentNode{Name: "x"},
						&py.IdentNode{Name: "y"},
						&py.IdentNode{Name: "z"},
					},
				},
			},
		},
		{
			name:  "expression statement",
			input: "foo()",
			want: []py.StmtNode{
				&py.ExprStmtNode{
					X: &py.CallExprNode{
						Fun:  "foo",
						Args: nil,
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
	})
}

func TestAsyncAwait(t *testing.T) {
	wrapStmt := func(input string) string {
		return "async def test():\n    " + strings.ReplaceAll(input, "\n", "\n    ")
	}

	unwrapStmt := func(prog *py.ProgramNode) interface{} {
		return prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
	}

	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + input
	}

	unwrapExpr := func(prog *py.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
		return stmts[0].(*py.AssignStmtNode).Rhs
	}

	stmtTests := []parseTestCase{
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

	exprTests := []parseTestCase{
		{
			name:  "await call expression",
			input: "await foo()",
			want: &py.AwaitExprNode{
				X: &py.CallExprNode{
					Fun:  "foo",
					Args: nil,
				},
			},
		},
	}

	runTestTable(t, stmtTests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
	})

	runTestTable(t, exprTests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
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
		return "async def test():\n    x = " + input
	}

	unwrapExpr := func(prog *py.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*py.FuncDeclNode).Body.Stmts
		return stmts[0].(*py.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "json marshal",
			input: "json_marshal(data)",
			want: &py.JsonMarshalNode{
				Value: &py.IdentNode{Name: "data"},
			},
		},
		{
			name:  "json unmarshal",
			input: "json_unmarshal(data, int)",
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

func TestComments(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "function with comments",
			input: `async def foo():
    # This is a comment
    x = 1  # inline comment
    # Another comment
    return x`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "foo",
						Body: py.BlockNode{
							Stmts: []py.StmtNode{
								&py.AssignStmtNode{
									Lhs: "x",
									Rhs: &py.BasicLitNode{Kind: py.LIT_INT, Value: "1"},
								},
								&py.ReturnStmtNode{
									Result: &py.IdentNode{Name: "x"},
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

func TestExpressions(t *testing.T) {
	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + input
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
			name:  "equality ==",
			input: "x == y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "==",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "not equal !=",
			input: "x != y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "!=",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "subtraction",
			input: "x - y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "-",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "multiplication",
			input: "x * y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "*",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "division",
			input: "x / y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "/",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "modulo",
			input: "x % y",
			want: &py.BinaryExprNode{
				X:  &py.IdentNode{Name: "x"},
				Op: "%",
				Y:  &py.IdentNode{Name: "y"},
			},
		},
		{
			name:  "unary minus",
			input: "-x",
			want: &py.UnaryExprNode{
				Op: "-",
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

func TestTypes(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "list type",
			input: `async def foo(items: list[int]) -> list[str]:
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
			input: `async def foo() -> tuple[int, str]:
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
			input: `async def foo() -> Queue[int]:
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
		{
			name: "tuple as parameter type",
			input: `async def foo(coords: tuple[int, int]) -> int:
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "foo",
						Params: []py.ParamNode{
							{
								Name: "coords",
								Type: &py.TupleTypeNode{
									Types: []py.TypeNode{
										&py.BasicTypeNode{Name: "int"},
										&py.BasicTypeNode{Name: "int"},
									},
								},
							},
						},
						Result: &py.BasicTypeNode{Name: "int"},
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
			name: "user-defined type",
			input: `async def process(data: MyCustomType) -> ResultType:
    x = 1`,
			want: &py.ProgramNode{
				Decls: []py.DeclNode{
					&py.FuncDeclNode{
						Name: "process",
						Params: []py.ParamNode{
							{
								Name: "data",
								Type: &py.UserTypeNode{Name: "MyCustomType"},
							},
						},
						Result: &py.UserTypeNode{Name: "ResultType"},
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

func TestMatch(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "match statement",
			input: `async def test():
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
											Pattern: &py.BasicLitNode{
												Kind:  py.LIT_INT,
												Value: "1",
											},
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{
														Kind:  py.LIT_INT,
														Value: "1",
													},
												},
											},
										},
										{
											Pattern: &py.BasicLitNode{
												Kind:  py.LIT_INT,
												Value: "2",
											},
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{
														Kind:  py.LIT_INT,
														Value: "2",
													},
												},
											},
										},
										{
											Default: true,
											Body: []py.StmtNode{
												&py.AssignStmtNode{
													Lhs: "y",
													Rhs: &py.BasicLitNode{
														Kind:  py.LIT_INT,
														Value: "0",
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
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestParseErrors(t *testing.T) {
	tests := []parseTestCase{
		{
			name:       "missing async keyword",
			input:      "def foo():\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected 'async'",
		},
		{
			name:       "missing colon after function",
			input:      "async def foo()\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected ':'",
		},
		{
			name:       "missing indent after colon",
			input:      "async def foo():\nx = 1",
			wantErr:    true,
			wantErrMsg: "expected 'INDENT'",
		},
		{
			name:       "unexpected token",
			input:      "async def foo():\n    @invalid",
			wantErr:    true,
			wantErrMsg: "unexpected token",
		},
		{
			name:       "missing def keyword",
			input:      "async foo():\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected 'def'",
		},
		{
			name:       "missing function name",
			input:      "async def ():\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected identifier",
		},
		{
			name:       "missing opening paren",
			input:      "async def foo:\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected '('",
		},
		{
			name:       "missing closing paren in func decl",
			input:      "async def foo(x: int:\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected ')'",
		},
		{
			name:       "missing colon in parameter",
			input:      "async def foo(x int):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected ':'",
		},
		{
			name:       "invalid type",
			input:      "async def foo(x: 123):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected type",
		},
		{
			name:       "list type missing bracket",
			input:      "async def foo(x: list):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected '['",
		},
		{
			name:       "list type missing close bracket",
			input:      "async def foo(x: list[int):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected ']'",
		},
		{
			name:       "tuple type missing bracket",
			input:      "async def foo(x: tuple):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected '['",
		},
		{
			name:       "queue type missing bracket",
			input:      "async def foo(x: Queue):\n    x = 1",
			wantErr:    true,
			wantErrMsg: "expected '['",
		},
		{
			name:       "unexpected dpslio",
			input:      "async def foo():\n    dpslio",
			wantErr:    true,
			wantErrMsg: "unexpected dpslio",
		},
		{
			name:       "for loop missing 'in'",
			input:      "async def foo():\n    for i items:\n        x = 1",
			wantErr:    true,
			wantErrMsg: "expected 'in'",
		},
		{
			name:       "enumerate missing paren",
			input:      "async def foo():\n    for i, v in enumerate items:\n        x = 1",
			wantErr:    true,
			wantErrMsg: "expected '('",
		},
		{
			name:       "match missing colon",
			input:      "async def foo():\n    match x\n        case 1:\n            y = 1",
			wantErr:    true,
			wantErrMsg: "expected ':'",
		},
		{
			name:       "case missing colon",
			input:      "async def foo():\n    match x:\n        case 1\n            y = 1",
			wantErr:    true,
			wantErrMsg: "expected ':'",
		},
		{
			name:       "missing closing paren in expr",
			input:      "async def foo():\n    x = (1 + 2",
			wantErr:    true,
			wantErrMsg: "expected ')'",
		},
		{
			name:       "missing closing bracket in list",
			input:      "async def foo():\n    x = [1, 2, 3",
			wantErr:    true,
			wantErrMsg: "expected ']'",
		},
		{
			name:       "json_marshal missing close paren",
			input:      "async def foo():\n    x = json_marshal(data",
			wantErr:    true,
			wantErrMsg: "expected ')'",
		},
		{
			name:       "json_unmarshal missing comma",
			input:      "async def foo():\n    x = json_unmarshal(data int)",
			wantErr:    true,
			wantErrMsg: "expected ','",
		},
		{
			name:       "queue creation missing bracket",
			input:      "async def foo():\n    x = dpslio.Queue(int)",
			wantErr:    true,
			wantErrMsg: "expected '['",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestErrorFormatting(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "error formatting with caret",
			input: `async def foo():
    x = @`,
			wantErrMsg: "unexpected token",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})

	tokens := py.Tokenize(tests[0].input)
	_, err := py.Parse(tokens, tests[0].input)

	errStr := err.Error()

	if !strings.Contains(errStr, "^") {
		t.Errorf("Error string doesn't contain position marker (^)")
	}

	if !strings.Contains(errStr, "x = @") {
		t.Errorf("Error string doesn't contain the problematic line")
	}
}
