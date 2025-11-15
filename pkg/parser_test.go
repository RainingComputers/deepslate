package dupher_test

import (
	"strings"
	"testing"

	du "github.com/RainingComputers/dupher/pkg"
)

func TestPackageDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name:  "simple package declaration",
			input: "package main",
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{},
				Decls:       []du.DeclNode{},
			},
		},
		{
			name:  "package with custom name",
			input: "package mypackage",
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "mypackage"},
				Imports:     []du.ImportDeclNode{},
				Decls:       []du.DeclNode{},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestImports(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "single import",
			input: `package main
import "fmt"`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{{Specs: []string{"fmt"}}},
				Decls:       []du.DeclNode{},
			},
		},
		{
			name: "multiple single imports",
			input: `package main
import "fmt"
import "strings"`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports: []du.ImportDeclNode{
					{Specs: []string{"fmt"}},
					{Specs: []string{"strings"}},
				},
				Decls: []du.DeclNode{},
			},
		},
		{
			name: "grouped imports",
			input: `package main
import (
	"fmt"
	"strings"
	"io"
)`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports: []du.ImportDeclNode{
					{Specs: []string{"fmt", "strings", "io"}},
				},
				Decls: []du.DeclNode{},
			},
		},
		{
			name:  "no imports",
			input: "package main",
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{},
				Decls:       []du.DeclNode{},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestFuncDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "function with no params and no return",
			input: `package main
func foo() {
}`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{},
				Decls: []du.DeclNode{
					&du.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body:   du.BlockNode{Stmts: []du.StmtNode{}},
					},
				},
			},
		},
		{
			name: "function with params and return type",
			input: `package main
func add(x int, y int) int {
	return x
}`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{},
				Decls: []du.DeclNode{
					&du.FuncDeclNode{
						Name: "add",
						Params: []du.ParamNode{
							{Name: "x", Type: &du.BasicTypeNode{Name: "int"}},
							{Name: "y", Type: &du.BasicTypeNode{Name: "int"}},
						},
						Result: &du.BasicTypeNode{Name: "int"},
						Body: du.BlockNode{
							Stmts: []du.StmtNode{
								&du.ReturnStmtNode{Result: &du.IdentNode{Name: "x"}},
							},
						},
					},
				},
			},
		},
		{
			name: "function with single param",
			input: `package main
func print(msg string) {
}`,
			want: &du.ProgramNode{
				PackageDecl: &du.PackageDeclNode{Name: "main"},
				Imports:     []du.ImportDeclNode{},
				Decls: []du.DeclNode{
					&du.FuncDeclNode{
						Name: "print",
						Params: []du.ParamNode{
							{Name: "msg", Type: &du.BasicTypeNode{Name: "string"}},
						},
						Body: du.BlockNode{Stmts: []du.StmtNode{}},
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
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapStmt := func(prog *du.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []du.StmtNode{}
		}

		funcDecl, ok := prog.Decls[0].(*du.FuncDeclNode)
		if !ok {
			return []du.StmtNode{}
		}

		return funcDecl.Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "go statement",
			input: "go foo()",
			want: []du.StmtNode{
				&du.GoStmtNode{Call: du.CallExprNode{Fun: "foo", Args: nil}},
			},
		},
		{
			name:  "send statement with channel",
			input: "ch <- 42",
			want: []du.StmtNode{
				&du.SendStmtNode{
					Chan:  "ch",
					Value: &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "assignment statement",
			input: "x = 10",
			want: []du.StmtNode{
				&du.AssignStmtNode{
					Lhs: "x",
					Rhs: &du.BasicLitNode{Kind: du.LIT_INT, Value: "10"},
				},
			},
		},
		{
			name:  "channel receive as expression statement",
			input: "<-ch",
			want: []du.StmtNode{
				&du.ExprStmtNode{
					X: &du.ChanRecvNode{
						Chan: "ch",
					},
				},
			},
		},
		{
			name: "if statement without else",
			input: `if x {
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Then: du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "if statement with else",
			input: `if x {
} else {
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Then: du.BlockNode{Stmts: []du.StmtNode{}},
					Else: &du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "if statement with else if",
			input: `if x {
	var a int = 1
} else if y {
	var b int = 2
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Then: du.BlockNode{Stmts: []du.StmtNode{
						&du.VarDeclNode{
							Name: "a",
							Type: &du.BasicTypeNode{Name: "int"},
							Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
						},
					}},
					Else: &du.BlockNode{Stmts: []du.StmtNode{
						&du.IfStmtNode{
							Cond: &du.IdentNode{Name: "y"},
							Then: du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "b",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
								},
							}},
						},
					}},
				},
			},
		},
		{
			name: "if statement with else if else",
			input: `if x {
	var a int = 1
} else if y {
	var b int = 2
} else {
	var c int = 3
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Then: du.BlockNode{Stmts: []du.StmtNode{
						&du.VarDeclNode{
							Name: "a",
							Type: &du.BasicTypeNode{Name: "int"},
							Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
						},
					}},
					Else: &du.BlockNode{Stmts: []du.StmtNode{
						&du.IfStmtNode{
							Cond: &du.IdentNode{Name: "y"},
							Then: du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "b",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
								},
							}},
							Else: &du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "c",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "3"},
								},
							}},
						},
					}},
				},
			},
		},
		{
			name: "nested if statements",
			input: `if a {
	if b {
		var x int = 1
	} else {
		var y int = 2
	}
} else {
	var z int = 3
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "a"},
					Then: du.BlockNode{Stmts: []du.StmtNode{
						&du.IfStmtNode{
							Cond: &du.IdentNode{Name: "b"},
							Then: du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "x",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
								},
							}},
							Else: &du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "y",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
								},
							}},
						},
					}},
					Else: &du.BlockNode{Stmts: []du.StmtNode{
						&du.VarDeclNode{
							Name: "z",
							Type: &du.BasicTypeNode{Name: "int"},
							Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "3"},
						},
					}},
				},
			},
		},
		{
			name: "multiple else if chain",
			input: `if x {
	var a int = 1
} else if y {
	var b int = 2
} else if z {
	var c int = 3
} else {
	var d int = 4
}`,
			want: []du.StmtNode{
				&du.IfStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Then: du.BlockNode{Stmts: []du.StmtNode{
						&du.VarDeclNode{
							Name: "a",
							Type: &du.BasicTypeNode{Name: "int"},
							Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
						},
					}},
					Else: &du.BlockNode{Stmts: []du.StmtNode{
						&du.IfStmtNode{
							Cond: &du.IdentNode{Name: "y"},
							Then: du.BlockNode{Stmts: []du.StmtNode{
								&du.VarDeclNode{
									Name: "b",
									Type: &du.BasicTypeNode{Name: "int"},
									Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
								},
							}},
							Else: &du.BlockNode{Stmts: []du.StmtNode{
								&du.IfStmtNode{
									Cond: &du.IdentNode{Name: "z"},
									Then: du.BlockNode{Stmts: []du.StmtNode{
										&du.VarDeclNode{
											Name: "c",
											Type: &du.BasicTypeNode{Name: "int"},
											Init: &du.BasicLitNode{
												Kind:  du.LIT_INT,
												Value: "3",
											},
										},
									}},
									Else: &du.BlockNode{Stmts: []du.StmtNode{
										&du.VarDeclNode{
											Name: "d",
											Type: &du.BasicTypeNode{Name: "int"},
											Init: &du.BasicLitNode{
												Kind:  du.LIT_INT,
												Value: "4",
											},
										},
									}},
								},
							}},
						},
					}},
				},
			},
		},
		{
			name: "for loop with condition",
			input: `for x {
}`,
			want: []du.StmtNode{
				&du.ForStmtNode{
					Cond: &du.IdentNode{Name: "x"},
					Body: du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "infinite for loop",
			input: `for {
}`,
			want: []du.StmtNode{
				&du.ForStmtNode{
					Body: du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "for range with single var",
			input: `for i := range items {
}`,
			want: []du.StmtNode{
				&du.ForStmtNode{
					Range: &du.RangeClauseNode{
						Key: "i",
						X:   &du.IdentNode{Name: "items"},
					},
					Body: du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "for range with two vars",
			input: `for k, v := range items {
}`,
			want: []du.StmtNode{
				&du.ForStmtNode{
					Range: &du.RangeClauseNode{
						Key:   "k",
						Value: func() *string { s := "v"; return &s }(),
						X:     &du.IdentNode{Name: "items"},
					},
					Body: du.BlockNode{Stmts: []du.StmtNode{}},
				},
			},
		},
		{
			name: "switch with expression",
			input: `switch x {
case 1:
case 2:
default:
}`,
			want: []du.StmtNode{
				&du.SwitchStmtNode{
					Tag: &du.IdentNode{Name: "x"},
					Cases: []du.CaseClauseNode{
						{
							X:    &du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
							Body: []du.StmtNode{},
						},
						{
							X:    &du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
							Body: []du.StmtNode{},
						},
						{Default: true, Body: []du.StmtNode{}},
					},
				},
			},
		},
		{
			name: "select statement",
			input: `select {
case <-ch:
case ch <- 42:
case x := <-ch2:
default:
}`,
			want: []du.StmtNode{
				&du.SelectStmtNode{
					Cases: []du.SelectCaseNode{
						{Op: &du.ChanRecvOpNode{Chan: "ch"}, Body: []du.StmtNode{}},
						{
							Op: &du.ChanSendOpNode{
								Chan:  "ch",
								Value: &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
							},
							Body: []du.StmtNode{},
						},
						{
							Op:   &du.ChanRecvAssignOpNode{Name: "x", Chan: "ch2"},
							Body: []du.StmtNode{},
						},
						{Default: true, Body: []du.StmtNode{}},
					},
				},
			},
		},
		{
			name:  "return without value",
			input: "return",
			want: []du.StmtNode{
				&du.ReturnStmtNode{},
			},
		},
		{
			name:  "return with value",
			input: "return 42",
			want: []du.StmtNode{
				&du.ReturnStmtNode{
					Result: &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "tuple assignment",
			input: "a, b = foo()",
			want: []du.StmtNode{
				&du.AssignTupleStmtNode{
					Lhs: []string{"a", "b"},
					Rhs: &du.CallExprNode{Fun: "foo", Args: nil},
				},
			},
		},
		{
			name:  "tuple short var decl",
			input: "x, y := bar()",
			want: []du.StmtNode{
				&du.ShortVarTupleDeclNode{
					Names: []string{"x", "y"},
					Init:  &du.CallExprNode{Fun: "bar", Args: nil},
				},
			},
		},
		{
			name:  "tuple return",
			input: "return x, y",
			want: []du.StmtNode{
				&du.ReturnTupleStmtNode{
					Results: []du.ExprNode{
						&du.IdentNode{Name: "x"},
						&du.IdentNode{Name: "y"},
					},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapStmt, unwrapStmt)
	})
}

func TestVarDecl(t *testing.T) {
	wrapStmt := func(input string) string {
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapStmt := func(prog *du.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []du.StmtNode{}
		}
		funcDecl, ok := prog.Decls[0].(*du.FuncDeclNode)
		if !ok {
			return []du.StmtNode{}
		}
		return funcDecl.Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "var declaration without init",
			input: "var x int",
			want: []du.StmtNode{
				&du.VarDeclNode{Name: "x", Type: &du.BasicTypeNode{Name: "int"}},
			},
		},
		{
			name:  "var declaration with init",
			input: "var x int = 42",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "x",
					Type: &du.BasicTypeNode{Name: "int"},
					Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "multiple var declarations",
			input: "var x int\nvar y bool = true\nvar z string = \"hello\"",
			want: []du.StmtNode{
				&du.VarDeclNode{Name: "x", Type: &du.BasicTypeNode{Name: "int"}},
				&du.VarDeclNode{
					Name: "y",
					Type: &du.BasicTypeNode{Name: "bool"},
					Init: &du.BasicLitNode{Kind: du.LIT_BOOL, Value: "true"},
				},
				&du.VarDeclNode{
					Name: "z",
					Type: &du.BasicTypeNode{Name: "string"},
					Init: &du.BasicLitNode{Kind: du.LIT_STRING, Value: "hello"},
				},
			},
		},
		{
			name:  "var with channel type",
			input: "var ch chan int",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "ch",
					Type: &du.ChanTypeNode{Elem: &du.BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with int type",
			input: "var m int",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "m",
					Type: &du.BasicTypeNode{Name: "int"},
				},
			},
		},
		{
			name:  "var with slice type",
			input: "var items []int",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "items",
					Type: &du.SliceTypeNode{Elem: &du.BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with nested slice type",
			input: "var matrix [][]string",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "matrix",
					Type: &du.SliceTypeNode{
						Elem: &du.SliceTypeNode{
							Elem: &du.BasicTypeNode{Name: "string"},
						},
					},
				},
			},
		},
		{
			name:  "var with user-defined type",
			input: "var person Person",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "person",
					Type: &du.UserTypeNode{Name: "Person"},
				},
			},
		},
		{
			name:  "var with imported type",
			input: "var client http.Client",
			want: []du.StmtNode{
				&du.VarDeclNode{
					Name: "client",
					Type: &du.UserTypeNode{Name: "http.Client"},
				},
			},
		},
		{
			name:  "short var decl",
			input: "x := 42",
			want: []du.StmtNode{
				&du.ShortVarDeclNode{
					Name: "x",
					Init: &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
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
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapExpr := func(prog *du.ProgramNode) interface{} {
		funcDecl, ok := prog.Decls[0].(*du.FuncDeclNode)
		if !ok {
			return nil
		}

		if len(funcDecl.Body.Stmts) != 1 {
			return nil
		}

		exprStmt, ok := funcDecl.Body.Stmts[0].(*du.ExprStmtNode)
		if !ok {
			return nil
		}

		return exprStmt.X
	}

	tests := []parseTestCase{
		{
			name:  "identifier",
			input: "x",
			want:  &du.IdentNode{Name: "x"},
		},
		{
			name:  "int literal",
			input: "42",
			want:  &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
		},
		{
			name:  "float literal",
			input: "3.14",
			want:  &du.BasicLitNode{Kind: du.LIT_FLOAT, Value: "3.14"},
		},
		{
			name:  "string literal",
			input: `"hello"`,
			want:  &du.BasicLitNode{Kind: du.LIT_STRING, Value: "hello"},
		},
		{
			name:  "empty string literal",
			input: `""`,
			want:  &du.BasicLitNode{Kind: du.LIT_STRING, Value: ""},
		},
		{
			name:  "string with escape sequence",
			input: `"hello\nworld"`,
			want:  &du.BasicLitNode{Kind: du.LIT_STRING, Value: "hello\\nworld"},
		},
		{
			name:  "string with tab escape",
			input: `"tab\there"`,
			want:  &du.BasicLitNode{Kind: du.LIT_STRING, Value: "tab\\there"},
		},
		{
			name:  "bool true",
			input: "true",
			want:  &du.BasicLitNode{Kind: du.LIT_BOOL, Value: "true"},
		},
		{
			name:  "bool false",
			input: "false",
			want:  &du.BasicLitNode{Kind: du.LIT_BOOL, Value: "false"},
		},
		{
			name:  "duration literal time.Second",
			input: "time.Second",
			want:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Second"},
		},
		{
			name:  "duration literal time.Millisecond",
			input: "time.Millisecond",
			want:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Millisecond"},
		},
		{
			name:  "duration literal time.Minute",
			input: "time.Minute",
			want:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Minute"},
		},
		{
			name:  "duration literal time.Hour",
			input: "time.Hour",
			want:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Hour"},
		},
		{
			name:  "binary expr add",
			input: "x + y",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "+",
				Y:  &du.IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr multiply",
			input: "x * y",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "*",
				Y:  &du.IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr precedence",
			input: "x + y * z",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "+",
				Y: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "y"},
					Op: "*",
					Y:  &du.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison equal",
			input: "x == y",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "==",
				Y:  &du.IdentNode{Name: "y"},
			},
		},
		{
			name:  "logical and",
			input: "x && y",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "&&",
				Y:  &du.IdentNode{Name: "y"},
			},
		},
		{
			name:  "unary not",
			input: "!x",
			want: &du.UnaryExprNode{
				Op: "!",
				X:  &du.IdentNode{Name: "x"},
			},
		},
		{
			name:  "unary minus",
			input: "-42",
			want: &du.UnaryExprNode{
				Op: "-",
				X:  &du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
			},
		},
		{
			name:  "channel receive",
			input: "x + (<-ch)",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "+",
				Y: &du.ChanRecvNode{
					Chan: "ch",
				},
			},
		},
		{
			name:  "function call no args",
			input: "foo()",
			want:  &du.CallExprNode{Fun: "foo", Args: nil},
		},
		{
			name:  "function call one arg",
			input: "foo(42)",
			want: &du.CallExprNode{
				Fun:  "foo",
				Args: []du.ExprNode{&du.BasicLitNode{Kind: du.LIT_INT, Value: "42"}},
			},
		},
		{
			name:  "function call multiple args",
			input: "foo(x, y, 42)",
			want: &du.CallExprNode{
				Fun: "foo",
				Args: []du.ExprNode{
					&du.IdentNode{Name: "x"},
					&du.IdentNode{Name: "y"},
					&du.BasicLitNode{Kind: du.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "make chan without size",
			input: "make(chan int)",
			want: &du.ChanExprNode{
				Type: &du.BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "make chan with size",
			input: "make(chan string, 10)",
			want: &du.ChanExprNode{
				Type: &du.BasicTypeNode{Name: "string"},
				Size: &du.BasicLitNode{Kind: du.LIT_INT, Value: "10"},
			},
		},
		{
			name:  "slice literal empty",
			input: "[]int{}",
			want: &du.SliceLiteralNode{
				Type:  &du.BasicTypeNode{Name: "int"},
				Elems: nil,
			},
		},
		{
			name:  "slice literal with elements",
			input: "[]int{1, 2, 3}",
			want: &du.SliceLiteralNode{
				Type: &du.BasicTypeNode{Name: "int"},
				Elems: []du.ExprNode{
					&du.BasicLitNode{Kind: du.LIT_INT, Value: "1"},
					&du.BasicLitNode{Kind: du.LIT_INT, Value: "2"},
					&du.BasicLitNode{Kind: du.LIT_INT, Value: "3"},
				},
			},
		},
		{
			name:  "parentheses override multiplication",
			input: "(x + y) * z",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "+",
					Y:  &du.IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &du.IdentNode{Name: "z"},
			},
		},
		{
			name:  "multiplication binds tighter than addition",
			input: "x + y * z + w",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "+",
					Y: &du.BinaryExprNode{
						X:  &du.IdentNode{Name: "y"},
						Op: "*",
						Y:  &du.IdentNode{Name: "z"},
					},
				},
				Op: "+",
				Y:  &du.IdentNode{Name: "w"},
			},
		},
		{
			name:  "logical and binds tighter than logical or",
			input: "x || y && z",
			want: &du.BinaryExprNode{
				X:  &du.IdentNode{Name: "x"},
				Op: "||",
				Y: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "y"},
					Op: "&&",
					Y:  &du.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison binds tighter than logical and",
			input: "x < y && z > w",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "<",
					Y:  &du.IdentNode{Name: "y"},
				},
				Op: "&&",
				Y: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "z"},
					Op: ">",
					Y:  &du.IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "complex expression",
			input: "x + y * z == w && a || b",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X: &du.BinaryExprNode{
						X: &du.BinaryExprNode{
							X:  &du.IdentNode{Name: "x"},
							Op: "+",
							Y: &du.BinaryExprNode{
								X:  &du.IdentNode{Name: "y"},
								Op: "*",
								Y:  &du.IdentNode{Name: "z"},
							},
						},
						Op: "==",
						Y:  &du.IdentNode{Name: "w"},
					},
					Op: "&&",
					Y:  &du.IdentNode{Name: "a"},
				},
				Op: "||",
				Y:  &du.IdentNode{Name: "b"},
			},
		},
		{
			name:  "parentheses simple grouping",
			input: "(x)",
			want:  &du.IdentNode{Name: "x"},
		},
		{
			name:  "parentheses nested grouping",
			input: "((x + y) * z)",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "+",
					Y:  &du.IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &du.IdentNode{Name: "z"},
			},
		},
		{
			name:  "parentheses mixed with operations",
			input: "(x + y) * (z - w)",
			want: &du.BinaryExprNode{
				X: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "+",
					Y:  &du.IdentNode{Name: "y"},
				},
				Op: "*",
				Y: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "z"},
					Op: "-",
					Y:  &du.IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "parentheses with function calls",
			input: "foo((x + y), z)",
			want: &du.CallExprNode{
				Fun: "foo",
				Args: []du.ExprNode{
					&du.BinaryExprNode{
						X:  &du.IdentNode{Name: "x"},
						Op: "+",
						Y:  &du.IdentNode{Name: "y"},
					},
					&du.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "parentheses with channel receive",
			input: "(<-ch) + x",
			want: &du.BinaryExprNode{
				X: &du.ChanRecvNode{
					Chan: "ch",
				},
				Op: "+",
				Y:  &du.IdentNode{Name: "x"},
			},
		},
		{
			name:  "duration multiplication int * time.Duration",
			input: "5 * time.Second",
			want: &du.BinaryExprNode{
				X:  &du.BasicLitNode{Kind: du.LIT_INT, Value: "5"},
				Op: "*",
				Y:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Second"},
			},
		},
		{
			name:  "duration multiplication time.Duration * int",
			input: "time.Millisecond * 100",
			want: &du.BinaryExprNode{
				X:  &du.BasicLitNode{Kind: du.LIT_DURATION, Value: "time.Millisecond"},
				Op: "*",
				Y:  &du.BasicLitNode{Kind: du.LIT_INT, Value: "100"},
			},
		},
		{
			name:  "JsonMarshal with identifier",
			input: "JsonMarshal(data)",
			want: &du.JsonMarshalNode{
				Value: &du.IdentNode{Name: "data"},
			},
		},
		{
			name:  "JsonMarshal with binary expression",
			input: "JsonMarshal(x + y)",
			want: &du.JsonMarshalNode{
				Value: &du.BinaryExprNode{
					X:  &du.IdentNode{Name: "x"},
					Op: "+",
					Y:  &du.IdentNode{Name: "y"},
				},
			},
		},
		{
			name:  "JsonMarshal with function call",
			input: "JsonMarshal(getUser())",
			want: &du.JsonMarshalNode{
				Value: &du.CallExprNode{
					Fun:  "getUser",
					Args: nil,
				},
			},
		},
		{
			name:  "JsonUnmarshal with slice type",
			input: "JsonUnmarshal[[]int](bytes)",
			want: &du.JsonUnmarshalNode{
				TargetType: &du.SliceTypeNode{
					Elem: &du.BasicTypeNode{Name: "int"},
				},
				Data: &du.IdentNode{Name: "bytes"},
			},
		},
		{
			name:  "JsonUnmarshal with chan type",
			input: "JsonUnmarshal[chan string](data)",
			want: &du.JsonUnmarshalNode{
				TargetType: &du.ChanTypeNode{
					Elem: &du.BasicTypeNode{Name: "string"},
				},
				Data: &du.IdentNode{Name: "data"},
			},
		},
		{
			name:  "JsonUnmarshal with basic type",
			input: "JsonUnmarshal[int](bytes)",
			want: &du.JsonUnmarshalNode{
				TargetType: &du.BasicTypeNode{Name: "int"},
				Data:       &du.IdentNode{Name: "bytes"},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapExpr, unwrapExpr)
	})
}

func TestAllTypes(t *testing.T) {
	wrapType := func(input string) string {
		return "package main\nfunc test() {\nvar x " + input + "\n}"
	}

	unwrapType := func(prog *du.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return nil
		}
		funcDecl, ok := prog.Decls[0].(*du.FuncDeclNode)
		if !ok || len(funcDecl.Body.Stmts) == 0 {
			return nil
		}
		varDecl, ok := funcDecl.Body.Stmts[0].(*du.VarDeclNode)
		if !ok {
			return nil
		}
		return varDecl.Type
	}

	tests := []parseTestCase{
		{
			name:  "int type",
			input: "int",
			want:  &du.BasicTypeNode{Name: "int"},
		},
		{
			name:  "bool type",
			input: "bool",
			want:  &du.BasicTypeNode{Name: "bool"},
		},
		{
			name:  "string type",
			input: "string",
			want:  &du.BasicTypeNode{Name: "string"},
		},
		{
			name:  "float64 type",
			input: "float64",
			want:  &du.BasicTypeNode{Name: "float64"},
		},
		{
			name:  "sync.Mutex type",
			input: "sync.Mutex",
			want:  &du.BasicTypeNode{Name: "sync.Mutex"},
		},
		{
			name:  "sync.WaitGroup type",
			input: "sync.WaitGroup",
			want:  &du.BasicTypeNode{Name: "sync.WaitGroup"},
		},
		{
			name:  "time.Duration type",
			input: "time.Duration",
			want:  &du.BasicTypeNode{Name: "time.Duration"},
		},
		{
			name:  "channel type",
			input: "chan int",
			want:  &du.ChanTypeNode{Elem: &du.BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested channel type",
			input: "chan chan bool",
			want: &du.ChanTypeNode{
				Elem: &du.ChanTypeNode{Elem: &du.BasicTypeNode{Name: "bool"}},
			},
		},
		{
			name:  "slice type",
			input: "[]int",
			want:  &du.SliceTypeNode{Elem: &du.BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested slice type",
			input: "[][]bool",
			want: &du.SliceTypeNode{
				Elem: &du.SliceTypeNode{Elem: &du.BasicTypeNode{Name: "bool"}},
			},
		},
		{
			name:  "slice of channels",
			input: "[]chan string",
			want: &du.SliceTypeNode{
				Elem: &du.ChanTypeNode{Elem: &du.BasicTypeNode{Name: "string"}},
			},
		},
		{
			name:  "user-defined type",
			input: "MyStruct",
			want:  &du.UserTypeNode{Name: "MyStruct"},
		},
		{
			name:  "imported type",
			input: "http.Client",
			want:  &du.UserTypeNode{Name: "http.Client"},
		},
		{
			name:  "slice of user type",
			input: "[]Person",
			want:  &du.SliceTypeNode{Elem: &du.UserTypeNode{Name: "Person"}},
		},
		{
			name:  "channel of user type",
			input: "chan Message",
			want:  &du.ChanTypeNode{Elem: &du.UserTypeNode{Name: "Message"}},
		},
		{
			name:  "tuple type with two types",
			input: "(int, string)",
			want: &du.TupleTypeNode{
				Types: []du.TypeNode{
					&du.BasicTypeNode{Name: "int"},
					&du.BasicTypeNode{Name: "string"},
				},
			},
		},
		{
			name:  "tuple type with three types",
			input: "([]byte, error, bool)",
			want: &du.TupleTypeNode{
				Types: []du.TypeNode{
					&du.SliceTypeNode{Elem: &du.BasicTypeNode{Name: "byte"}},
					&du.UserTypeNode{Name: "error"},
					&du.BasicTypeNode{Name: "bool"},
				},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, wrapType, unwrapType)
	})
}

func TestCompletePrograms(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "hello world program",
			input: `package main
import "fmt"
func main() {
	Println("Hello, World!")
}`,
		},
		{
			name: "program with variables and functions",
			input: `package main
import (
	"fmt"
	"sync"
)
func increment() {
	var counter int
	counter = counter + 1
}
func main() {
	var wg sync.WaitGroup
	var counter int
	for counter < 10 {
		go increment()
	}
}`,
		},
		{
			name: "program with channels",
			input: `package main
func sender() {
	var ch chan int
	ch <- 42
}
func receiver() {
	var ch chan int
	var x int
	x = (<-ch)
}
func main() {
	var ch chan int
	ch = make(chan int)
	go sender()
	go receiver()
}`,
		},
		{
			name: "program with switch and select",
			input: `package main
func test(x int) {
	var ch chan int
	switch x {
	case 1:
	default:
	}

	select {
	case (<-ch):
	default:
	}
}`,
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestComplexNesting(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "complex nested structure",
			input: `package main
func complex() {
	var items []int
	var ch chan int
	for i, v := range items {
		if i > 10 {
			switch i {
			case 20:
				for {
					select {
					case <-ch:
						if v == 0 {
							return
						} else {
							ch <- v + 1
						}
					default:
						return
					}
				}
			default:
				return
			}
		}
	}
}`,
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestParseErrors(t *testing.T) {
	tests := []parseTestCase{
		{
			name:        "missing package keyword",
			input:       "main",
			wantErrMsg:  "expected 'package'",
			wantErrLine: 1,
		},
		{
			name:        "missing package name",
			input:       "package",
			wantErrMsg:  "expected identifier",
			wantErrLine: 1,
		},
		{
			name:        "missing import keyword",
			input:       "package main\n\"fmt\"",
			wantErrMsg:  "expected",
			wantErrLine: 2,
		},
		{
			name:        "import group missing open paren",
			input:       "package main\nimport \"fmt\")",
			wantErrMsg:  "expected",
			wantErrLine: 2,
		},
		{
			name:        "import group missing close paren",
			input:       "package main\nimport (\n\"fmt\"",
			wantErrMsg:  "expected ')'",
			wantErrLine: 3,
		},
		{
			name:        "invalid import spec",
			input:       "package main\nimport 123",
			wantErrMsg:  "expected",
			wantErrLine: 2,
		},
		{
			name:        "missing func keyword",
			input:       "package main\nmain() {}",
			wantErrMsg:  "expected",
			wantErrLine: 2,
		},
		{
			name:        "invalid function declaration",
			input:       "package main\nfunc () {}",
			wantErrMsg:  "expected identifier",
			wantErrLine: 2,
		},
		{
			name:        "missing open paren in func params",
			input:       "package main\nfunc test) {}",
			wantErrMsg:  "expected '('",
			wantErrLine: 2,
		},
		{
			name:        "missing close paren in func params",
			input:       "package main\nfunc test( {}",
			wantErrMsg:  "expected identifier",
			wantErrLine: 2,
		},
		{
			name:        "missing opening brace",
			input:       "package main\nfunc test() }",
			wantErrMsg:  "expected type",
			wantErrLine: 2,
		},
		{
			name:        "missing closing brace",
			input:       "package main\nfunc test() {",
			wantErrMsg:  "expected '}'",
			wantErrLine: 2,
		},
		{
			name:        "missing type in var decl",
			input:       "package main\nfunc test() {\nvar x\n}",
			wantErrMsg:  "expected type",
			wantErrLine: 4,
		},
		{
			name:        "missing close bracket in slice type",
			input:       "package main\nfunc test() {\nvar x [int\n}",
			wantErrMsg:  "expected ']'",
			wantErrLine: 3,
		},
		{
			name:        "go statement without call",
			input:       "package main\nfunc test() {\ngo x\n}",
			wantErrMsg:  "go statement requires a function call",
			wantErrLine: 4,
		},
		{
			name:        "missing walrus in range",
			input:       "package main\nfunc test() {\nfor i = range x {\n}\n}",
			wantErrMsg:  "expected '{'",
			wantErrLine: 3,
		},
		{
			name:        "missing range keyword",
			input:       "package main\nfunc test() {\nfor i := x {\n}\n}",
			wantErrMsg:  "expected 'range'",
			wantErrLine: 3,
		},
		{
			name:        "missing colon in case",
			input:       "package main\nfunc test() {\nswitch x {\ncase 1\n}\n}",
			wantErrMsg:  "expected ':'",
			wantErrLine: 5,
		},
		{
			name:        "missing colon in default",
			input:       "package main\nfunc test() {\nswitch x {\ndefault\n}\n}",
			wantErrMsg:  "expected ':'",
			wantErrLine: 5,
		},
		{
			name:        "invalid select case operation",
			input:       "package main\nfunc test() {\nselect {\ncase x:\n}\n}",
			wantErrMsg:  "expected channel operation",
			wantErrLine: 4,
		},
		{
			name:        "missing channel after recv in select",
			input:       "package main\nfunc test() {\nselect {\ncase x := <- :\n}\n}",
			wantErrMsg:  "expected channel identifier after <-",
			wantErrLine: 4,
		},
		{
			name:        "missing channel after recv",
			input:       "package main\nfunc test() {\n<- + x\n}",
			wantErrMsg:  "expected channel identifier after <-",
			wantErrLine: 3,
		},
		{
			name:        "invalid token in expression",
			input:       "package main\nfunc test() {\n@\n}",
			wantErrMsg:  "unexpected token",
			wantErrLine: 3,
		},
		{
			name:        "missing close paren in expression",
			input:       "package main\nfunc test() {\n(x\n}",
			wantErrMsg:  "expected ')'",
			wantErrLine: 4,
		},
		{
			name:        "missing close paren in call",
			input:       "package main\nfunc test() {\nfoo(\n}",
			wantErrMsg:  "unexpected token",
			wantErrLine: 4,
		},
		{
			name:        "missing chan in make",
			input:       "package main\nfunc test() {\nmake(int)\n}",
			wantErrMsg:  "expected 'chan' after 'make('",
			wantErrLine: 3,
		},
		{
			name:        "missing open bracket in slice literal",
			input:       "package main\nfunc test() {\n]int{}\n}",
			wantErrMsg:  "expected",
			wantErrLine: 3,
		},
		{
			name:        "missing close bracket in slice literal",
			input:       "package main\nfunc test() {\n[int{}\n}",
			wantErrMsg:  "expected ']'",
			wantErrLine: 3,
		},
		{
			name:        "missing open brace in slice literal",
			input:       "package main\nfunc test() {\n[]int}\n}",
			wantErrMsg:  "expected '{'",
			wantErrLine: 3,
		},
		{
			name:        "missing close brace in slice literal",
			input:       "package main\nfunc test() {\n[]int{\n}",
			wantErrMsg:  "expected '}'",
			wantErrLine: 4,
		},
		{
			name:        "invalid literal",
			input:       "package main\nfunc test() {\nvar x int = var\n}",
			wantErrMsg:  "unexpected token",
			wantErrLine: 3,
		},
		{
			name:        "expected func declaration at top level",
			input:       "package main\nvar x int",
			wantErrMsg:  "expected func declaration",
			wantErrLine: 2,
		},
		{
			name:        "expected = or := after identifier list",
			input:       "package main\nfunc test() {\na, b\n}",
			wantErrMsg:  "expected = or := after identifier list",
			wantErrLine: 4,
		},
		{
			name:        "expected duration unit after time.",
			input:       "package main\nfunc test() {\ntime. + x\n}",
			wantErrMsg:  "expected duration unit after time.",
			wantErrLine: 3,
		},
		{
			name:        "unknown duration unit",
			input:       "package main\nfunc test() {\ntime.InvalidUnit\n}",
			wantErrMsg:  "unknown duration unit",
			wantErrLine: 3,
		},
		{
			name:        "JsonMarshal missing close paren",
			input:       "package main\nfunc test() {\nJsonMarshal(x\n}",
			wantErrMsg:  "expected ')'",
			wantErrLine: 4,
		},
		{
			name:        "JsonUnmarshal missing type bracket",
			input:       "package main\nfunc test() {\nx := JsonUnmarshal int](data)\n}",
			wantErrMsg:  "unexpected token ']'",
			wantErrLine: 3,
		},
		{
			name:        "JsonUnmarshal missing close bracket",
			input:       "package main\nfunc test() {\nJsonUnmarshal[int(data)\n}",
			wantErrMsg:  "expected ']'",
			wantErrLine: 3,
		},
		{
			name:        "JsonUnmarshal missing open paren",
			input:       "package main\nfunc test() {\nJsonUnmarshal[int]data)\n}",
			wantErrMsg:  "expected '('",
			wantErrLine: 3,
		},
		{
			name:        "JsonUnmarshal missing close paren",
			input:       "package main\nfunc test() {\nJsonUnmarshal[int](data\n}",
			wantErrMsg:  "expected ')'",
			wantErrLine: 4,
		},
		{
			name:        "tuple assignment with invalid RHS",
			input:       "package main\nfunc test() {\na, b = @\n}",
			wantErrMsg:  "unexpected token",
			wantErrLine: 3,
		},
		{
			name:        "tuple short var with invalid RHS",
			input:       "package main\nfunc test() {\nx, y := @\n}",
			wantErrMsg:  "unexpected token",
			wantErrLine: 3,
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
			input: `package main
func test() {
	x = @
}`,
			wantErrMsg: "unexpected token",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})

	tokens := du.Tokenize(tests[0].input)
	_, err := du.Parse(tokens, tests[0].input)

	parseErr := err.(*du.ParseError)
	errStr := parseErr.Error()

	if !strings.Contains(errStr, "^") {
		t.Errorf("Error string doesn't contain position marker (^)")
	}

	if !strings.Contains(errStr, "x = @") {
		t.Errorf("Error string doesn't contain the problematic line")
	}

}
