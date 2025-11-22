package dython_test

import (
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers/dython"
)

func TestFuncDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "function with no params and no return",
			input: `async def foo():
    x = 1`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "add",
						Params: []dython.ParamNode{
							{Name: "x", Type: &dython.BasicTypeNode{Name: "int"}},
							{Name: "y", Type: &dython.BasicTypeNode{Name: "int"}},
						},
						Result: &dython.BasicTypeNode{Name: "int"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.ReturnStmtNode{Result: &dython.IdentNode{Name: "x"}},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name:   "process",
						Result: &dython.BasicTypeNode{Name: "int"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.ReturnStmtNode{
									Result: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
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

	unwrapStmt := func(prog *dython.ProgramNode) interface{} {
		return prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "variable declaration",
			input: "x: int",
			want: []dython.StmtNode{
				&dython.VarDeclNode{
					Name: "x",
					Type: &dython.BasicTypeNode{Name: "int"},
				},
			},
		},
		{
			name:  "variable declaration with init",
			input: "x: int = 5",
			want: []dython.StmtNode{
				&dython.VarDeclNode{
					Name: "x",
					Type: &dython.BasicTypeNode{Name: "int"},
					Init: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "5"},
				},
			},
		},
		{
			name:  "assignment",
			input: "x = 10",
			want: []dython.StmtNode{
				&dython.AssignStmtNode{
					Lhs: "x",
					Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "10"},
				},
			},
		},
		{
			name:  "tuple assignment",
			input: "x, y = foo()",
			want: []dython.StmtNode{
				&dython.AssignTupleStmtNode{
					Lhs: []string{"x", "y"},
					Rhs: &dython.CallExprNode{Fun: "foo", Args: nil},
				},
			},
		},
		{
			name:  "if statement",
			input: "if x > 0:\n    y = 1",
			want: []dython.StmtNode{
				&dython.IfStmtNode{
					Cond: &dython.BinaryExprNode{
						X:  &dython.IdentNode{Name: "x"},
						Op: ">",
						Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
					},
					Then: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "y",
								Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
							},
						},
					},
				},
			},
		},
		{
			name:  "if-else statement",
			input: "if x > 0:\n    y = 1\nelse:\n    y = 2",
			want: []dython.StmtNode{
				&dython.IfStmtNode{
					Cond: &dython.BinaryExprNode{
						X:  &dython.IdentNode{Name: "x"},
						Op: ">",
						Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
					},
					Then: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "y",
								Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
							},
						},
					},
					Else: &dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "y",
								Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
							},
						},
					},
				},
			},
		},
		{
			name:  "if-elif statement",
			input: "if x > 0:\n    y = 1\nelif x < 0:\n    y = 2",
			want: []dython.StmtNode{
				&dython.IfStmtNode{
					Cond: &dython.BinaryExprNode{
						X:  &dython.IdentNode{Name: "x"},
						Op: ">",
						Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
					},
					Then: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "y",
								Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
							},
						},
					},
					Else: &dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.IfStmtNode{
								Cond: &dython.BinaryExprNode{
									X:  &dython.IdentNode{Name: "x"},
									Op: "<",
									Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
								},
								Then: dython.BlockNode{
									Stmts: []dython.StmtNode{
										&dython.AssignStmtNode{
											Lhs: "y",
											Rhs: &dython.BasicLitNode{
												Kind:  dython.LIT_INT,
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
			want: []dython.StmtNode{
				&dython.IfStmtNode{
					Cond: &dython.BinaryExprNode{
						X:  &dython.IdentNode{Name: "x"},
						Op: ">",
						Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
					},
					Then: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "y",
								Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
							},
						},
					},
					Else: &dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.IfStmtNode{
								Cond: &dython.BinaryExprNode{
									X:  &dython.IdentNode{Name: "x"},
									Op: "<",
									Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "0"},
								},
								Then: dython.BlockNode{
									Stmts: []dython.StmtNode{
										&dython.AssignStmtNode{
											Lhs: "y",
											Rhs: &dython.BasicLitNode{
												Kind:  dython.LIT_INT,
												Value: "2",
											},
										},
									},
								},
								Else: &dython.BlockNode{
									Stmts: []dython.StmtNode{
										&dython.AssignStmtNode{
											Lhs: "y",
											Rhs: &dython.BasicLitNode{
												Kind:  dython.LIT_INT,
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
			want: []dython.StmtNode{
				&dython.WhileStmtNode{
					Cond: &dython.BinaryExprNode{
						X:  &dython.IdentNode{Name: "x"},
						Op: "<",
						Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "10"},
					},
					Body: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "x",
								Rhs: &dython.BinaryExprNode{
									X:  &dython.IdentNode{Name: "x"},
									Op: "+",
									Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: []dython.StmtNode{
				&dython.ForStmtNode{
					Key:  "i",
					Iter: &dython.IdentNode{Name: "items"},
					Body: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "x",
								Rhs: &dython.IdentNode{Name: "i"},
							},
						},
					},
				},
			},
		},
		{
			name:  "for loop with enumerate",
			input: "for i, v in enumerate(items):\n    x = v",
			want: []dython.StmtNode{
				&dython.ForStmtNode{
					Key: "i",
					Value: func() *string {
						s := "v"
						return &s
					}(),
					Iter: &dython.IdentNode{Name: "items"},
					Body: dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.AssignStmtNode{
								Lhs: "x",
								Rhs: &dython.IdentNode{Name: "v"},
							},
						},
					},
				},
			},
		},
		{
			name:  "return without value",
			input: "return",
			want: []dython.StmtNode{
				&dython.ReturnStmtNode{
					Result: nil,
				},
			},
		},
		{
			name:  "return tuple",
			input: "return x, y, z",
			want: []dython.StmtNode{
				&dython.ReturnTupleStmtNode{
					Results: []dython.ExprNode{
						&dython.IdentNode{Name: "x"},
						&dython.IdentNode{Name: "y"},
						&dython.IdentNode{Name: "z"},
					},
				},
			},
		},
		{
			name:  "expression statement",
			input: "foo()",
			want: []dython.StmtNode{
				&dython.ExprStmtNode{
					X: &dython.CallExprNode{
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

	unwrapStmt := func(prog *dython.ProgramNode) interface{} {
		return prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
	}

	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + input
	}

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	stmtTests := []parseTestCase{
		{
			name:  "create task",
			input: "dpslio.create_task(worker())",
			want: []dython.StmtNode{
				&dython.CreateTaskStmtNode{
					Call: dython.CallExprNode{Fun: "worker", Args: nil},
				},
			},
		},
		{
			name:  "queue put",
			input: "await q.put(5)",
			want: []dython.StmtNode{
				&dython.QueuePutStmtNode{
					Queue: "q",
					Value: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "5"},
				},
			},
		},
	}

	exprTests := []parseTestCase{
		{
			name:  "await call expression",
			input: "await foo()",
			want: &dython.AwaitExprNode{
				X: &dython.CallExprNode{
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

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "queue creation",
			input: "dpslio.Queue[int]()",
			want: &dython.QueueExprNode{
				Type: &dython.BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "queue creation with size",
			input: "dpslio.Queue[str](10)",
			want: &dython.QueueExprNode{
				Type: &dython.BasicTypeNode{Name: "str"},
				Size: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "10"},
			},
		},
		{
			name:  "queue get",
			input: "await q.get()",
			want: &dython.QueueGetNode{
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

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "json marshal",
			input: "json_marshal(data)",
			want: &dython.JsonMarshalNode{
				Value: &dython.IdentNode{Name: "data"},
			},
		},
		{
			name:  "json unmarshal",
			input: "json_unmarshal(data, int)",
			want: &dython.JsonUnmarshalNode{
				TargetType: &dython.BasicTypeNode{Name: "int"},
				Data:       &dython.IdentNode{Name: "data"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
								},
								&dython.ReturnStmtNode{
									Result: &dython.IdentNode{Name: "x"},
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

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "integer literal",
			input: "42",
			want:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "42"},
		},
		{
			name:  "float literal",
			input: "3.14",
			want:  &dython.BasicLitNode{Kind: dython.LIT_FLOAT, Value: "3.14"},
		},
		{
			name:  "string literal",
			input: `"hello"`,
			want:  &dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "hello"},
		},
		{
			name:  "True literal",
			input: "True",
			want:  &dython.BasicLitNode{Kind: dython.LIT_BOOL, Value: "True"},
		},
		{
			name:  "False literal",
			input: "False",
			want:  &dython.BasicLitNode{Kind: dython.LIT_BOOL, Value: "False"},
		},
		{
			name:  "addition",
			input: "1 + 2",
			want: &dython.BinaryExprNode{
				X:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
				Op: "+",
				Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
			},
		},
		{
			name:  "logical or",
			input: "a or b",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "a"},
				Op: "or",
				Y:  &dython.IdentNode{Name: "b"},
			},
		},
		{
			name:  "logical and",
			input: "a and b",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "a"},
				Op: "and",
				Y:  &dython.IdentNode{Name: "b"},
			},
		},
		{
			name:  "not expression",
			input: "not x",
			want: &dython.UnaryExprNode{
				Op: "not",
				X:  &dython.IdentNode{Name: "x"},
			},
		},
		{
			name:  "equality ==",
			input: "x == y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "==",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "not equal !=",
			input: "x != y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "!=",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "subtraction",
			input: "x - y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "-",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "multiplication",
			input: "x * y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "*",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "division",
			input: "x / y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "/",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "modulo",
			input: "x % y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: "%",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "unary minus",
			input: "-x",
			want: &dython.UnaryExprNode{
				Op: "-",
				X:  &dython.IdentNode{Name: "x"},
			},
		},
		{
			name:  "function call",
			input: "foo(1, 2)",
			want: &dython.CallExprNode{
				Fun: "foo",
				Args: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
				},
			},
		},
		{
			name:  "list literal",
			input: "[1, 2, 3]",
			want: &dython.ListLiteralNode{
				Elems: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "3"},
				},
			},
		},
		{
			name:  "empty list",
			input: "[]",
			want:  &dython.ListLiteralNode{Elems: nil},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Params: []dython.ParamNode{
							{
								Name: "items",
								Type: &dython.ListTypeNode{
									Elem: &dython.BasicTypeNode{Name: "int"},
								},
							},
						},
						Result: &dython.ListTypeNode{
							Elem: &dython.BasicTypeNode{Name: "str"},
						},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Result: &dython.TupleTypeNode{
							Types: []dython.TypeNode{
								&dython.BasicTypeNode{Name: "int"},
								&dython.BasicTypeNode{Name: "str"},
							},
						},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Result: &dython.QueueTypeNode{
							Elem: &dython.BasicTypeNode{Name: "int"},
						},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Params: []dython.ParamNode{
							{
								Name: "coords",
								Type: &dython.TupleTypeNode{
									Types: []dython.TypeNode{
										&dython.BasicTypeNode{Name: "int"},
										&dython.BasicTypeNode{Name: "int"},
									},
								},
							},
						},
						Result: &dython.BasicTypeNode{Name: "int"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "process",
						Params: []dython.ParamNode{
							{
								Name: "data",
								Type: &dython.UserTypeNode{Name: "MyCustomType"},
							},
						},
						Result: &dython.UserTypeNode{Name: "ResultType"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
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
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "test",
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.MatchStmtNode{
									Expr: &dython.IdentNode{Name: "x"},
									Cases: []dython.CaseClauseNode{
										{
											Pattern: &dython.BasicLitNode{
												Kind:  dython.LIT_INT,
												Value: "1",
											},
											Body: []dython.StmtNode{
												&dython.AssignStmtNode{
													Lhs: "y",
													Rhs: &dython.BasicLitNode{
														Kind:  dython.LIT_INT,
														Value: "1",
													},
												},
											},
										},
										{
											Pattern: &dython.BasicLitNode{
												Kind:  dython.LIT_INT,
												Value: "2",
											},
											Body: []dython.StmtNode{
												&dython.AssignStmtNode{
													Lhs: "y",
													Rhs: &dython.BasicLitNode{
														Kind:  dython.LIT_INT,
														Value: "2",
													},
												},
											},
										},
										{
											Default: true,
											Body: []dython.StmtNode{
												&dython.AssignStmtNode{
													Lhs: "y",
													Rhs: &dython.BasicLitNode{
														Kind:  dython.LIT_INT,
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

	tokens := dython.Tokenize(tests[0].input)
	_, err := dython.Parse(tokens, tests[0].input)

	errStr := err.Error()

	if !strings.Contains(errStr, "^") {
		t.Errorf("Error string doesn't contain position marker (^)")
	}

	if !strings.Contains(errStr, "x = @") {
		t.Errorf("Error string doesn't contain the problematic line")
	}
}
