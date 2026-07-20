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
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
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
								&dython.ReturnStmtNode{
									Result: &dython.IdentNode{Name: "x"},
								},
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
		{
			name: "two function declarations",
			input: `async def foo() -> int:
    return 1

async def bar() -> int:
    return 2`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name:   "foo",
						Result: &dython.BasicTypeNode{Name: "int"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.ReturnStmtNode{
									Result: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
					&dython.FuncDeclNode{
						Name:   "bar",
						Result: &dython.BasicTypeNode{Name: "int"},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.ReturnStmtNode{
									Result: &dython.BasicLitNode{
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
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestImplicitLineJoining(t *testing.T) {
	declTests := []parseTestCase{
		{
			name: "wrapped signature with trailing comma",
			input: `async def add(
    x: int,
    y: int,
) -> int:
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

	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + strings.ReplaceAll(input, "\n", "\n    ")
	}

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	exprTests := []parseTestCase{
		{
			name: "wrapped call with trailing comma",
			input: `pure_add(
    a,
    b,
)`,
			want: &dython.CallExprNode{
				Fun: "pure_add",
				Args: []dython.ExprNode{
					&dython.IdentNode{Name: "a"},
					&dython.IdentNode{Name: "b"},
				},
			},
		},
		{
			name: "wrapped list with trailing comma",
			input: `[
    a,
    b,
]`,
			want: &dython.ListLiteralNode{
				Elems: []dython.ExprNode{
					&dython.IdentNode{Name: "a"},
					&dython.IdentNode{Name: "b"},
				},
			},
		},
		{
			name: "wrapped dict with trailing comma",
			input: `{
    "a": a,
    "b": b,
}`,
			want: &dython.DictLiteralNode{
				Keys: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "a"},
					&dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "b"},
				},
				Values: []dython.ExprNode{
					&dython.IdentNode{Name: "a"},
					&dython.IdentNode{Name: "b"},
				},
			},
		},
	}

	runTestTable(t, declTests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})

	runTestTable(t, exprTests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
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
								Rhs: &dython.BasicLitNode{
									Kind:  dython.LIT_INT,
									Value: "1",
								},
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
								Rhs: &dython.BasicLitNode{
									Kind:  dython.LIT_INT,
									Value: "1",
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
									Value: "2",
								},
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
								Rhs: &dython.BasicLitNode{
									Kind:  dython.LIT_INT,
									Value: "1",
								},
							},
						},
					},
					Else: &dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.IfStmtNode{
								Cond: &dython.BinaryExprNode{
									X:  &dython.IdentNode{Name: "x"},
									Op: "<",
									Y: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "0",
									},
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
								Rhs: &dython.BasicLitNode{
									Kind:  dython.LIT_INT,
									Value: "1",
								},
							},
						},
					},
					Else: &dython.BlockNode{
						Stmts: []dython.StmtNode{
							&dython.IfStmtNode{
								Cond: &dython.BinaryExprNode{
									X:  &dython.IdentNode{Name: "x"},
									Op: "<",
									Y: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "0",
									},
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
									Y: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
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
		{
			name:  "done task group statement",
			input: "await wg.done()",
			want: []dython.StmtNode{
				&dython.DoneTaskGroupStmtNode{
					Group: "wg",
				},
			},
		},
		{
			name:  "lock statement",
			input: "await mu.acquire()",
			want: []dython.StmtNode{
				&dython.LockStmtNode{
					Ident: "mu",
				},
			},
		},
		{
			name:  "unlock statement",
			input: "await mu.release()",
			want: []dython.StmtNode{
				&dython.UnlockStmtNode{
					Ident: "mu",
				},
			},
		},
	}

	exprTests := []parseTestCase{
		{
			name:  "await call expression",
			input: "await foo()",
			want: &dython.AwaitCallExprNode{
				X: dython.CallExprNode{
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

func TestWaitGroup(t *testing.T) {
	wrapStmt := func(input string) string {
		return "async def test():\n    " + strings.ReplaceAll(input, "\n", "\n    ")
	}

	unwrapStmt := func(prog *dython.ProgramNode) interface{} {
		return prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "wait group var decl",
			input: "wg: dpslio.WaitGroup = dpslio.WaitGroup()",
			want: []dython.StmtNode{
				&dython.VarDeclNode{
					Name: "wg",
					Type: &dython.WaitGroupTypeNode{},
					Init: &dython.WaitGroupExprNode{},
				},
			},
		},
		{
			name:  "add wait group statement",
			input: "wg.add(2)",
			want: []dython.StmtNode{
				&dython.AddTaskGroupStmtNode{
					Group: "wg",
					Value: &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
				},
			},
		},
		{
			name:  "wait statement",
			input: "await wg.wait()",
			want: []dython.StmtNode{
				&dython.WaitTaskGroupStmtNode{
					Group: "wg",
				},
			},
		},
		{
			name:  "done statement",
			input: "await wg.done()",
			want: []dython.StmtNode{
				&dython.DoneTaskGroupStmtNode{
					Group: "wg",
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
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
		{
			name:  "lock expression",
			input: "dpslio.Lock()",
			want:  &dython.LockExprNode{},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
	})
}

func TestCallExprAndBuiltins(t *testing.T) {
	wrapExpr := func(input string) string {
		return "async def test():\n    x = " + input
	}

	unwrapExpr := func(prog *dython.ProgramNode) interface{} {
		stmts := prog.Decls[0].(*dython.FuncDeclNode).Body.Stmts
		return stmts[0].(*dython.AssignStmtNode).Rhs
	}

	tests := []parseTestCase{
		{
			name:  "simple call",
			input: "json_marshal(data)",
			want: &dython.CallExprNode{
				Fun:  "json_marshal",
				Args: []dython.ExprNode{&dython.IdentNode{Name: "data"}},
			},
		},
		{
			name:  "call with type param",
			input: "json_unmarshal[int](data)",
			want: &dython.CallExprNode{
				Fun:       "json_unmarshal",
				TypeParam: &dython.BasicTypeNode{Name: "int"},
				Args:      []dython.ExprNode{&dython.IdentNode{Name: "data"}},
			},
		},
		{
			name:  "call with list type param",
			input: "json_unmarshal[list[int]](data)",
			want: &dython.CallExprNode{
				Fun:       "json_unmarshal",
				TypeParam: &dython.ListTypeNode{Elem: &dython.BasicTypeNode{Name: "int"}},
				Args:      []dython.ExprNode{&dython.IdentNode{Name: "data"}},
			},
		},
		{
			name:  "isinstance",
			input: "isinstance(value, str)",
			want: &dython.IsInstanceNode{
				Value: &dython.IdentNode{Name: "value"},
				Type:  &dython.BasicTypeNode{Name: "str"},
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
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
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
		{
			name:  "dict literal",
			input: `{"a": 1, "b": 2}`,
			want: &dython.DictLiteralNode{
				Keys: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "a"},
					&dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "b"},
				},
				Values: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
				},
			},
		},
		{
			name:  "empty dict",
			input: "{}",
			want:  &dython.DictLiteralNode{Keys: nil, Values: nil},
		},
		{
			name:  "bytes literal",
			input: `b"hello"`,
			want:  &dython.BasicLitNode{Kind: dython.LIT_BYTES, Value: "hello"},
		},
		{
			name:  "parenthesized expression",
			input: "(1 + 2)",
			want: &dython.BinaryExprNode{
				X:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
				Op: "+",
				Y:  &dython.BasicLitNode{Kind: dython.LIT_INT, Value: "2"},
			},
		},
		{
			name:  "greater than",
			input: "x > y",
			want: &dython.BinaryExprNode{
				X:  &dython.IdentNode{Name: "x"},
				Op: ">",
				Y:  &dython.IdentNode{Name: "y"},
			},
		},
		{
			name:  "dict literal with trailing comma",
			input: `{"x": 1,}`,
			want: &dython.DictLiteralNode{
				Keys: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_STRING, Value: "x"},
				},
				Values: []dython.ExprNode{
					&dython.BasicLitNode{Kind: dython.LIT_INT, Value: "1"},
				},
			},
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
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "dpslio queue type",
			input: `async def foo() -> dpslio.Queue[int]:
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
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "dpslio lock type",
			input: `async def foo() -> dpslio.Lock:
    x = 1`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name:   "foo",
						Result: &dython.LockTypeNode{},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "dpslio wait group type",
			input: `async def foo() -> dpslio.WaitGroup:
    x = 1`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name:   "foo",
						Result: &dython.WaitGroupTypeNode{},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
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
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "dict type",
			input: `async def foo(items: dict[str, int]) -> dict[str, int]:
    x = 1`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "foo",
						Params: []dython.ParamNode{
							{
								Name: "items",
								Type: &dython.DictTypeNode{
									Key:   &dython.BasicTypeNode{Name: "str"},
									Value: &dython.BasicTypeNode{Name: "int"},
								},
							},
						},
						Result: &dython.DictTypeNode{
							Key:   &dython.BasicTypeNode{Name: "str"},
							Value: &dython.BasicTypeNode{Name: "int"},
						},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "result type",
			input: `async def fetch() -> bytes | DSError:
    x = 1`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "fetch",
						Result: &dython.ResultTypeNode{
							BaseType: &dython.BasicTypeNode{Name: "bytes"},
						},
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.AssignStmtNode{
									Lhs: "x",
									Rhs: &dython.BasicLitNode{
										Kind:  dython.LIT_INT,
										Value: "1",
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

func TestSelect(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "select statement",
			input: `async def test():
    match dpslio.select:
        case _ if await b.get():
            pass
        case _ if x := await a.get():
            bar(x)
        case _:
            pass`,
			want: &dython.ProgramNode{
				Decls: []dython.DeclNode{
					&dython.FuncDeclNode{
						Name: "test",
						Body: dython.BlockNode{
							Stmts: []dython.StmtNode{
								&dython.SelectStmtNode{
									Cases: []dython.SelectCaseNode{
										{
											Op: &dython.QueueGetOpNode{Queue: "b"},
											Body: []dython.StmtNode{
												&dython.ExprStmtNode{
													X: &dython.IdentNode{Name: "pass"},
												},
											},
										},
										{
											Op: &dython.QueueGetAssignOpNode{
												Name:  "x",
												Queue: "a",
											},
											Body: []dython.StmtNode{
												&dython.ExprStmtNode{
													X: &dython.CallExprNode{
														Fun: "bar",
														Args: []dython.ExprNode{
															&dython.IdentNode{Name: "x"},
														},
													},
												},
											},
										},
										{
											Default: true,
											Body: []dython.StmtNode{
												&dython.ExprStmtNode{
													X: &dython.IdentNode{Name: "pass"},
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
	tests := []parseErrorTestCase{
		{
			name:  "missing async keyword",
			input: "def foo():\n    x = 1",

			expectedError: "expected 'async'",
		},
		{
			name:  "missing colon after function",
			input: "async def foo()\n    x = 1",

			expectedError: "expected ':'",
		},
		{
			name:  "missing indent after colon",
			input: "async def foo():\nx = 1",

			expectedError: "expected 'INDENT'",
		},
		{
			name:  "unexpected token",
			input: "async def foo():\n    @invalid",

			expectedError: "unexpected token",
		},
		{
			name:  "missing def keyword",
			input: "async foo():\n    x = 1",

			expectedError: "expected 'def'",
		},
		{
			name:  "missing function name",
			input: "async def ():\n    x = 1",

			expectedError: "expected identifier",
		},
		{
			name:  "missing opening paren",
			input: "async def foo:\n    x = 1",

			expectedError: "expected '('",
		},
		{
			name:  "missing closing paren in func decl",
			input: "async def foo(x: int:\n    x = 1",

			expectedError: "expected ')'",
		},
		{
			name:  "missing colon in parameter",
			input: "async def foo(x int):\n    x = 1",

			expectedError: "expected ':'",
		},
		{
			name:  "invalid type",
			input: "async def foo(x: 123):\n    x = 1",

			expectedError: "expected type",
		},
		{
			name:  "list type missing bracket",
			input: "async def foo(x: list):\n    x = 1",

			expectedError: "expected '['",
		},
		{
			name:  "list type missing close bracket",
			input: "async def foo(x: list[int):\n    x = 1",

			expectedError: "expected ']'",
		},
		{
			name:  "dpslio queue type missing bracket",
			input: "async def foo(x: dpslio.Queue):\n    x = 1",

			expectedError: "expected '['",
		},
		{
			name:  "unexpected dpslio",
			input: "async def foo():\n    dpslio",

			expectedError: "unexpected dpslio",
		},
		{
			name:  "for loop missing 'in'",
			input: "async def foo():\n    for i items:\n        x = 1",

			expectedError: "expected 'in'",
		},
		{
			name:  "enumerate missing paren",
			input: "async def foo():\n    for i, v in enumerate items:\n        x = 1",

			expectedError: "expected '('",
		},
		{
			name:  "match missing colon",
			input: "async def foo():\n    match x\n        case 1:\n            y = 1",

			expectedError: "expected ':'",
		},
		{
			name:  "case missing colon",
			input: "async def foo():\n    match x:\n        case 1\n            y = 1",

			expectedError: "expected ':'",
		},
		{
			name:  "missing closing paren in expr",
			input: "async def foo():\n    x = (1 + 2",

			expectedError: "expected ')'",
		},
		{
			name:  "missing closing bracket in list",
			input: "async def foo():\n    x = [1, 2, 3",

			expectedError: "expected ']'",
		},
		{
			name:  "json_marshal missing close paren",
			input: "async def foo():\n    x = json_marshal(data",

			expectedError: "expected ')'",
		},
		{
			name:  "json_unmarshal missing comma",
			input: "async def foo():\n    x = json_unmarshal(data int)",

			expectedError: "expected ')'",
		},
		{
			name:  "queue creation missing bracket",
			input: "async def foo():\n    x = dpslio.Queue(int)",

			expectedError: "expected '['",
		},
		{
			name:          "lock missing open paren",
			input:         "async def foo():\n    x = dpslio.Lock)",
			expectedError: "expected '('",
		},
		{
			name:          "lock missing close paren",
			input:         "async def foo():\n    x = dpslio.Lock(",
			expectedError: "expected ')'",
		},
		{
			name:          "wait group missing open paren",
			input:         "async def foo():\n    x = dpslio.WaitGroup)",
			expectedError: "expected '('",
		},
		{
			name:          "wait group missing close paren",
			input:         "async def foo():\n    x = dpslio.WaitGroup(",
			expectedError: "expected ')'",
		},
		{
			name:  "add wait group missing open paren",
			input: "async def foo():\n    wg.add 2)",

			expectedError: "expected '('",
		},
		{
			name:  "add wait group missing close paren",
			input: "async def foo():\n    wg.add(2",

			expectedError: "expected ')'",
		},
		{
			name:  "await requires call expression",
			input: "async def foo():\n    x = await 123",

			expectedError: "expected 'IDENT'",
		},
		{
			name:  "dict type missing bracket",
			input: "async def foo(x: dict):\n    x = 1",

			expectedError: "expected '['",
		},
		{
			name:  "dict type missing comma",
			input: "async def foo(x: dict[str int]):\n    x = 1",

			expectedError: "expected ','",
		},
		{
			name:  "dict type missing close bracket",
			input: "async def foo(x: dict[str, int):\n    x = 1",

			expectedError: "expected ']'",
		},
		{
			name:          "dict literal missing close curly",
			input:         "async def foo():\n    x = {\"a\": 1",
			expectedError: "expected '}'",
		},
		{
			name:          "dpslio type missing dot",
			input:         "async def foo(x: dpslio Queue[int]):\n    x = 1",
			expectedError: "expected '.'",
		},
		{
			name:          "dpslio type invalid member",
			input:         "async def foo(x: dpslio.Foo):\n    x = 1",
			expectedError: "expected 'Queue', 'Lock' or 'WaitGroup'",
		},
		{
			name:          "dpslio queue type missing close bracket",
			input:         "async def foo(x: dpslio.Queue[int):\n    x = 1",
			expectedError: "expected ']'",
		},
		{
			name:          "dpslio expr invalid member",
			input:         "async def foo():\n    x = dpslio.Foo",
			expectedError: "expected 'Queue', 'Lock' or 'WaitGroup'",
		},
		{
			name:          "result type missing DSError",
			input:         "async def foo() -> int | Foo:\n    x = 1",
			expectedError: "expected 'DSError'",
		},
		{
			name:          "isinstance missing open paren",
			input:         "async def foo():\n    x = isinstance value, str)",
			expectedError: "expected '('",
		},
		{
			name:          "isinstance missing comma",
			input:         "async def foo():\n    x = isinstance(value str)",
			expectedError: "expected ','",
		},
		{
			name:          "isinstance missing close paren",
			input:         "async def foo():\n    x = isinstance(value, str",
			expectedError: "expected ')'",
		},
		{
			name:          "queue expr missing close bracket",
			input:         "async def foo():\n    x = dpslio.Queue[int()",
			expectedError: "expected ']'",
		},
		{
			name:          "queue expr missing open paren",
			input:         "async def foo():\n    x = dpslio.Queue[int]",
			expectedError: "expected '('",
		},
		{
			name:          "queue expr missing close paren",
			input:         "async def foo():\n    x = dpslio.Queue[int](10",
			expectedError: "expected ')'",
		},
		{
			name:          "create task missing close paren",
			input:         "async def foo():\n    dpslio.create_task(worker()",
			expectedError: "expected ')'",
		},
		{
			name:          "queue put missing close paren",
			input:         "async def foo():\n    await q.put(5",
			expectedError: "expected ')'",
		},
		{
			name:          "wait task group missing open paren",
			input:         "async def foo():\n    await wg.wait)",
			expectedError: "expected '('",
		},
		{
			name:          "wait task group missing close paren",
			input:         "async def foo():\n    await wg.wait(",
			expectedError: "expected ')'",
		},
		{
			name:          "done task group missing open paren",
			input:         "async def foo():\n    await wg.done)",
			expectedError: "expected '('",
		},
		{
			name:          "done task group missing close paren",
			input:         "async def foo():\n    await wg.done(",
			expectedError: "expected ')'",
		},
		{
			name:          "lock stmt missing open paren",
			input:         "async def foo():\n    await mu.acquire)",
			expectedError: "expected '('",
		},
		{
			name:          "lock stmt missing close paren",
			input:         "async def foo():\n    await mu.acquire(",
			expectedError: "expected ')'",
		},
		{
			name:          "unlock stmt missing open paren",
			input:         "async def foo():\n    await mu.release)",
			expectedError: "expected '('",
		},
		{
			name:          "unlock stmt missing close paren",
			input:         "async def foo():\n    await mu.release(",
			expectedError: "expected ')'",
		},
		{
			name: "select case missing underscore",
			input: `async def foo():
    match dpslio.select:
        case x if await q.get():
            pass`,
			expectedError: "expected '_'",
		},
		{
			name: "select case missing colon",
			input: `async def foo():
    match dpslio.select:
        case _ if await q.get()
            pass`,
			expectedError: "expected ':'",
		},
		{
			name:          "dict literal missing colon in kv",
			input:         "async def foo():\n    x = {\"a\" 1}",
			expectedError: "expected ':'",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseErrorTestCase) {
		runParserErrorTest(t, tt)
	})
}

func TestErrorFormatting(t *testing.T) {
	tests := []parseErrorTestCase{
		{
			name: "error formatting with caret",
			input: `async def foo():
    x = @`,
			expectedError: "unexpected token",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseErrorTestCase) {
		runParserErrorTest(t, tt)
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
