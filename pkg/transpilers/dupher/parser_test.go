package dupher_test

import (
	"strings"
	"testing"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
)

func TestPackageDecl(t *testing.T) {
	tests := []parseTestCase{
		{
			name:  "simple package declaration",
			input: "package main",
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls:       []dupher.DeclNode{},
			},
		},
		{
			name:  "package with custom name",
			input: "package mypackage",
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "mypackage"},
				Imports:     []dupher.ImportDeclNode{},
				Decls:       []dupher.DeclNode{},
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
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports: []dupher.ImportDeclNode{
					{Specs: []dupher.ImportSpecNode{{Path: "fmt"}}},
				},
				Decls: []dupher.DeclNode{},
			},
		},
		{
			name: "multiple single imports",
			input: `package main
import "fmt"
import "strings"`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports: []dupher.ImportDeclNode{
					{Specs: []dupher.ImportSpecNode{{Path: "fmt"}}},
					{Specs: []dupher.ImportSpecNode{{Path: "strings"}}},
				},
				Decls: []dupher.DeclNode{},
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
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports: []dupher.ImportDeclNode{
					{Specs: []dupher.ImportSpecNode{
						{Path: "fmt"},
						{Path: "strings"},
						{Path: "io"},
					}},
				},
				Decls: []dupher.DeclNode{},
			},
		},
		{
			name:  "no imports",
			input: "package main",
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls:       []dupher.DeclNode{},
			},
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseTestCase) {
		runParserTest(t, tt, nil, nil)
	})
}

func TestComments(t *testing.T) {
	tests := []parseTestCase{
		{
			name: "single line comment before package",
			input: `// This is a comment
package main`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls:       []dupher.DeclNode{},
			},
		},
		{
			name: "comment after package",
			input: `package main // comment
import "fmt"`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports: []dupher.ImportDeclNode{
					{Specs: []dupher.ImportSpecNode{{Path: "fmt"}}},
				},
				Decls: []dupher.DeclNode{},
			},
		},
		{
			name: "comments in imports",
			input: `package main
// Import packages
import (
	"fmt" // for printing
	// strings package
	"strings"
)`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports: []dupher.ImportDeclNode{
					{Specs: []dupher.ImportSpecNode{
						{Path: "fmt"},
						{Path: "strings"},
					}},
				},
				Decls: []dupher.DeclNode{},
			},
		},
		{
			name: "comments in function body",
			input: `package main
func foo() {
	// This is a comment
	var x int
	// Another comment
}`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls: []dupher.DeclNode{
					&dupher.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body: dupher.BlockNode{Stmts: []dupher.StmtNode{
							&dupher.VarDeclNode{
								Name: "x",
								Type: &dupher.BasicTypeNode{Name: "int"},
								Init: nil,
							},
						}},
					},
				},
			},
		},
		{
			name: "multiple comments between statements",
			input: `package main
func foo() {
	var x int
	// comment 1
	// comment 2
	var y int
}`,
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls: []dupher.DeclNode{
					&dupher.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body: dupher.BlockNode{Stmts: []dupher.StmtNode{
							&dupher.VarDeclNode{
								Name: "x",
								Type: &dupher.BasicTypeNode{Name: "int"},
								Init: nil,
							},
							&dupher.VarDeclNode{
								Name: "y",
								Type: &dupher.BasicTypeNode{Name: "int"},
								Init: nil,
							},
						}},
					},
				},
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
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls: []dupher.DeclNode{
					&dupher.FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body:   dupher.BlockNode{Stmts: []dupher.StmtNode{}},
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
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls: []dupher.DeclNode{
					&dupher.FuncDeclNode{
						Name: "add",
						Params: []dupher.ParamNode{
							{Name: "x", Type: &dupher.BasicTypeNode{Name: "int"}},
							{Name: "y", Type: &dupher.BasicTypeNode{Name: "int"}},
						},
						Result: &dupher.BasicTypeNode{Name: "int"},
						Body: dupher.BlockNode{
							Stmts: []dupher.StmtNode{
								&dupher.ReturnStmtNode{
									Result: &dupher.IdentNode{Name: "x"},
								},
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
			want: &dupher.ProgramNode{
				PackageDecl: &dupher.PackageDeclNode{Name: "main"},
				Imports:     []dupher.ImportDeclNode{},
				Decls: []dupher.DeclNode{
					&dupher.FuncDeclNode{
						Name: "print",
						Params: []dupher.ParamNode{
							{Name: "msg", Type: &dupher.BasicTypeNode{Name: "string"}},
						},
						Body: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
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

	unwrapStmt := func(prog *dupher.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []dupher.StmtNode{}
		}

		funcDecl, ok := prog.Decls[0].(*dupher.FuncDeclNode)
		if !ok {
			return []dupher.StmtNode{}
		}

		return funcDecl.Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "go statement",
			input: "go foo()",
			want: []dupher.StmtNode{
				&dupher.GoStmtNode{Call: dupher.CallExprNode{Fun: "foo", Args: nil}},
			},
		},
		{
			name:  "send statement with channel",
			input: "ch <- 42",
			want: []dupher.StmtNode{
				&dupher.SendStmtNode{
					Chan:  "ch",
					Value: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "assignment statement",
			input: "x = 10",
			want: []dupher.StmtNode{
				&dupher.AssignStmtNode{
					Lhs: "x",
					Rhs: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "10"},
				},
			},
		},
		{
			name:  "channel receive as expression statement",
			input: "<-ch",
			want: []dupher.StmtNode{
				&dupher.ExprStmtNode{
					X: &dupher.ChanRecvNode{
						Chan: "ch",
					},
				},
			},
		},
		{
			name: "if statement without else",
			input: `if x {
}`,
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
				},
			},
		},
		{
			name: "if statement with else",
			input: `if x {
} else {
}`,
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
					Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{}},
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
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.VarDeclNode{
							Name: "a",
							Type: &dupher.BasicTypeNode{Name: "int"},
							Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
						},
					}},
					Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.IfStmtNode{
							Cond: &dupher.IdentNode{Name: "y"},
							Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "b",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "2",
									},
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
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.VarDeclNode{
							Name: "a",
							Type: &dupher.BasicTypeNode{Name: "int"},
							Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
						},
					}},
					Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.IfStmtNode{
							Cond: &dupher.IdentNode{Name: "y"},
							Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "b",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "2",
									},
								},
							}},
							Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "c",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "3",
									},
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
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "a"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.IfStmtNode{
							Cond: &dupher.IdentNode{Name: "b"},
							Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "x",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "1",
									},
								},
							}},
							Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "y",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "2",
									},
								},
							}},
						},
					}},
					Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.VarDeclNode{
							Name: "z",
							Type: &dupher.BasicTypeNode{Name: "int"},
							Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "3"},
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
			want: []dupher.StmtNode{
				&dupher.IfStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.VarDeclNode{
							Name: "a",
							Type: &dupher.BasicTypeNode{Name: "int"},
							Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
						},
					}},
					Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
						&dupher.IfStmtNode{
							Cond: &dupher.IdentNode{Name: "y"},
							Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.VarDeclNode{
									Name: "b",
									Type: &dupher.BasicTypeNode{Name: "int"},
									Init: &dupher.BasicLitNode{
										Kind:  dupher.LIT_INT,
										Value: "2",
									},
								},
							}},
							Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
								&dupher.IfStmtNode{
									Cond: &dupher.IdentNode{Name: "z"},
									Then: dupher.BlockNode{Stmts: []dupher.StmtNode{
										&dupher.VarDeclNode{
											Name: "c",
											Type: &dupher.BasicTypeNode{Name: "int"},
											Init: &dupher.BasicLitNode{
												Kind:  dupher.LIT_INT,
												Value: "3",
											},
										},
									}},
									Else: &dupher.BlockNode{Stmts: []dupher.StmtNode{
										&dupher.VarDeclNode{
											Name: "d",
											Type: &dupher.BasicTypeNode{Name: "int"},
											Init: &dupher.BasicLitNode{
												Kind:  dupher.LIT_INT,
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
			want: []dupher.StmtNode{
				&dupher.ForStmtNode{
					Cond: &dupher.IdentNode{Name: "x"},
					Body: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
				},
			},
		},
		{
			name: "infinite for loop",
			input: `for {
}`,
			want: []dupher.StmtNode{
				&dupher.ForStmtNode{
					Body: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
				},
			},
		},
		{
			name: "for range with single var",
			input: `for i := range items {
}`,
			want: []dupher.StmtNode{
				&dupher.ForStmtNode{
					Range: &dupher.RangeClauseNode{
						Key: "i",
						X:   &dupher.IdentNode{Name: "items"},
					},
					Body: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
				},
			},
		},
		{
			name: "for range with two vars",
			input: `for k, v := range items {
}`,
			want: []dupher.StmtNode{
				&dupher.ForStmtNode{
					Range: &dupher.RangeClauseNode{
						Key:   "k",
						Value: func() *string { s := "v"; return &s }(),
						X:     &dupher.IdentNode{Name: "items"},
					},
					Body: dupher.BlockNode{Stmts: []dupher.StmtNode{}},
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
			want: []dupher.StmtNode{
				&dupher.SwitchStmtNode{
					Tag: &dupher.IdentNode{Name: "x"},
					Cases: []dupher.CaseClauseNode{
						{
							X:    &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
							Body: []dupher.StmtNode{},
						},
						{
							X:    &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "2"},
							Body: []dupher.StmtNode{},
						},
						{Default: true, Body: []dupher.StmtNode{}},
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
			want: []dupher.StmtNode{
				&dupher.SelectStmtNode{
					Cases: []dupher.SelectCaseNode{
						{
							Op:   &dupher.ChanRecvOpNode{Chan: "ch"},
							Body: []dupher.StmtNode{},
						},
						{
							Op: &dupher.ChanSendOpNode{
								Chan: "ch",
								Value: &dupher.BasicLitNode{
									Kind:  dupher.LIT_INT,
									Value: "42",
								},
							},
							Body: []dupher.StmtNode{},
						},
						{
							Op:   &dupher.ChanRecvAssignOpNode{Name: "x", Chan: "ch2"},
							Body: []dupher.StmtNode{},
						},
						{Default: true, Body: []dupher.StmtNode{}},
					},
				},
			},
		},
		{
			name:  "return without value",
			input: "return",
			want: []dupher.StmtNode{
				&dupher.ReturnStmtNode{},
			},
		},
		{
			name:  "return with value",
			input: "return 42",
			want: []dupher.StmtNode{
				&dupher.ReturnStmtNode{
					Result: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "tuple assignment",
			input: "a, b = foo()",
			want: []dupher.StmtNode{
				&dupher.AssignTupleStmtNode{
					Lhs: []string{"a", "b"},
					Rhs: &dupher.CallExprNode{Fun: "foo", Args: nil},
				},
			},
		},
		{
			name:  "tuple short var decl",
			input: "x, y := bar()",
			want: []dupher.StmtNode{
				&dupher.ShortVarTupleDeclNode{
					Names: []string{"x", "y"},
					Init:  &dupher.CallExprNode{Fun: "bar", Args: nil},
				},
			},
		},
		{
			name:  "tuple return",
			input: "return x, y",
			want: []dupher.StmtNode{
				&dupher.ReturnTupleStmtNode{
					Results: []dupher.ExprNode{
						&dupher.IdentNode{Name: "x"},
						&dupher.IdentNode{Name: "y"},
					},
				},
			},
		},
		{
			name:  "add task group statement",
			input: "wg.Add(worker())",
			want: []dupher.StmtNode{
				&dupher.AddTaskGroupStmtNode{
					Group: "wg",
					Task:  &dupher.CallExprNode{Fun: "worker", Args: nil},
				},
			},
		},
		{
			name:  "done task group statement",
			input: "wg.Done()",
			want: []dupher.StmtNode{
				&dupher.DoneTaskGroupStmtNode{
					Group: "wg",
				},
			},
		},
		{
			name:  "lock statement",
			input: "mu.Lock()",
			want: []dupher.StmtNode{
				&dupher.LockStmtNode{
					Ident: "mu",
				},
			},
		},
		{
			name:  "unlock statement",
			input: "mu.Unlock()",
			want: []dupher.StmtNode{
				&dupher.UnlockStmtNode{
					Ident: "mu",
				},
			},
		},
		{
			name:  "wait task group statement",
			input: "wg.Wait()",
			want: []dupher.StmtNode{
				&dupher.WaitTaskGroupStmtNode{
					Group: "wg",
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

	unwrapStmt := func(prog *dupher.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []dupher.StmtNode{}
		}
		funcDecl, ok := prog.Decls[0].(*dupher.FuncDeclNode)
		if !ok {
			return []dupher.StmtNode{}
		}
		return funcDecl.Body.Stmts
	}

	tests := []parseTestCase{
		{
			name:  "var declaration without init",
			input: "var x int",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{Name: "x", Type: &dupher.BasicTypeNode{Name: "int"}},
			},
		},
		{
			name:  "var declaration with init",
			input: "var x int = 42",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "x",
					Type: &dupher.BasicTypeNode{Name: "int"},
					Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "multiple var declarations",
			input: "var x int\nvar y bool = true\nvar z string = \"hello\"",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{Name: "x", Type: &dupher.BasicTypeNode{Name: "int"}},
				&dupher.VarDeclNode{
					Name: "y",
					Type: &dupher.BasicTypeNode{Name: "bool"},
					Init: &dupher.BasicLitNode{Kind: dupher.LIT_BOOL, Value: "true"},
				},
				&dupher.VarDeclNode{
					Name: "z",
					Type: &dupher.BasicTypeNode{Name: "string"},
					Init: &dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "hello"},
				},
			},
		},
		{
			name:  "var with channel type",
			input: "var ch chan int",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "ch",
					Type: &dupher.ChanTypeNode{Elem: &dupher.BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with int type",
			input: "var m int",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "m",
					Type: &dupher.BasicTypeNode{Name: "int"},
				},
			},
		},
		{
			name:  "var with slice type",
			input: "var items []int",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "items",
					Type: &dupher.SliceTypeNode{Elem: &dupher.BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with nested slice type",
			input: "var matrix [][]string",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "matrix",
					Type: &dupher.SliceTypeNode{
						Elem: &dupher.SliceTypeNode{
							Elem: &dupher.BasicTypeNode{Name: "string"},
						},
					},
				},
			},
		},
		{
			name:  "var with user-defined type",
			input: "var person Person",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "person",
					Type: &dupher.UserTypeNode{Name: "Person"},
				},
			},
		},
		{
			name:  "var with imported type",
			input: "var client http.Client",
			want: []dupher.StmtNode{
				&dupher.VarDeclNode{
					Name: "client",
					Type: &dupher.UserTypeNode{Name: "http.Client"},
				},
			},
		},
		{
			name:  "short var decl",
			input: "x := 42",
			want: []dupher.StmtNode{
				&dupher.ShortVarDeclNode{
					Name: "x",
					Init: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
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

	unwrapExpr := func(prog *dupher.ProgramNode) interface{} {
		funcDecl, ok := prog.Decls[0].(*dupher.FuncDeclNode)
		if !ok {
			return nil
		}

		if len(funcDecl.Body.Stmts) != 1 {
			return nil
		}

		exprStmt, ok := funcDecl.Body.Stmts[0].(*dupher.ExprStmtNode)
		if !ok {
			return nil
		}

		return exprStmt.X
	}

	tests := []parseTestCase{
		{
			name:  "identifier",
			input: "x",
			want:  &dupher.IdentNode{Name: "x"},
		},
		{
			name:  "int literal",
			input: "42",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
		},
		{
			name:  "float literal",
			input: "3.14",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_FLOAT, Value: "3.14"},
		},
		{
			name:  "string literal",
			input: `"hello"`,
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "hello"},
		},
		{
			name:  "empty string literal",
			input: `""`,
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: ""},
		},
		{
			name:  "string with escape sequence",
			input: `"hello\nworld"`,
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "hello\\nworld"},
		},
		{
			name:  "string with tab escape",
			input: `"tab\there"`,
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "tab\\there"},
		},
		{
			name:  "bool true",
			input: "true",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_BOOL, Value: "true"},
		},
		{
			name:  "bool false",
			input: "false",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_BOOL, Value: "false"},
		},
		{
			name:  "duration literal time.Second",
			input: "time.Second",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_DURATION, Value: "time.Second"},
		},
		{
			name:  "duration literal time.Millisecond",
			input: "time.Millisecond",
			want: &dupher.BasicLitNode{
				Kind:  dupher.LIT_DURATION,
				Value: "time.Millisecond",
			},
		},
		{
			name:  "duration literal time.Minute",
			input: "time.Minute",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_DURATION, Value: "time.Minute"},
		},
		{
			name:  "duration literal time.Hour",
			input: "time.Hour",
			want:  &dupher.BasicLitNode{Kind: dupher.LIT_DURATION, Value: "time.Hour"},
		},
		{
			name:  "binary expr add",
			input: "x + y",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "+",
				Y:  &dupher.IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr multiply",
			input: "x * y",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "*",
				Y:  &dupher.IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr precedence",
			input: "x + y * z",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "+",
				Y: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "y"},
					Op: "*",
					Y:  &dupher.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison equal",
			input: "x == y",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "==",
				Y:  &dupher.IdentNode{Name: "y"},
			},
		},
		{
			name:  "logical and",
			input: "x && y",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "&&",
				Y:  &dupher.IdentNode{Name: "y"},
			},
		},
		{
			name:  "unary not",
			input: "!x",
			want: &dupher.UnaryExprNode{
				Op: "!",
				X:  &dupher.IdentNode{Name: "x"},
			},
		},
		{
			name:  "unary minus",
			input: "-42",
			want: &dupher.UnaryExprNode{
				Op: "-",
				X:  &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
			},
		},
		{
			name:  "channel receive",
			input: "x + (<-ch)",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "+",
				Y: &dupher.ChanRecvNode{
					Chan: "ch",
				},
			},
		},
		{
			name:  "function call no args",
			input: "foo()",
			want:  &dupher.CallExprNode{Fun: "foo", Args: nil},
		},
		{
			name:  "function call one arg",
			input: "foo(42)",
			want: &dupher.CallExprNode{
				Fun: "foo",
				Args: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "function call multiple args",
			input: "foo(x, y, 42)",
			want: &dupher.CallExprNode{
				Fun: "foo",
				Args: []dupher.ExprNode{
					&dupher.IdentNode{Name: "x"},
					&dupher.IdentNode{Name: "y"},
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "make chan without size",
			input: "make(chan int)",
			want: &dupher.ChanExprNode{
				Type: &dupher.BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "make chan with size",
			input: "make(chan string, 10)",
			want: &dupher.ChanExprNode{
				Type: &dupher.BasicTypeNode{Name: "string"},
				Size: &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "10"},
			},
		},
		{
			name:  "slice literal empty",
			input: "[]int{}",
			want: &dupher.SliceLiteralNode{
				Type:  &dupher.BasicTypeNode{Name: "int"},
				Elems: nil,
			},
		},
		{
			name:  "map literal empty",
			input: "map[string]int{}",
			want: &dupher.MapLiteralNode{
				KeyType:   &dupher.BasicTypeNode{Name: "string"},
				ValueType: &dupher.BasicTypeNode{Name: "int"},
				Keys:      nil,
				Values:    nil,
			},
		},
		{
			name:  "map literal with elements",
			input: `map[string]int{"a": 1, "b": 2}`,
			want: &dupher.MapLiteralNode{
				KeyType:   &dupher.BasicTypeNode{Name: "string"},
				ValueType: &dupher.BasicTypeNode{Name: "int"},
				Keys: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "a"},
					&dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "b"},
				},
				Values: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "2"},
				},
			},
		},
		{
			name:  "map literal with trailing comma",
			input: `map[string]int{"a": 1,}`,
			want: &dupher.MapLiteralNode{
				KeyType:   &dupher.BasicTypeNode{Name: "string"},
				ValueType: &dupher.BasicTypeNode{Name: "int"},
				Keys: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_STRING, Value: "a"},
				},
				Values: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
				},
			},
		},
		{
			name:  "slice literal with elements",
			input: "[]int{1, 2, 3}",
			want: &dupher.SliceLiteralNode{
				Type: &dupher.BasicTypeNode{Name: "int"},
				Elems: []dupher.ExprNode{
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "1"},
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "2"},
					&dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "3"},
				},
			},
		},
		{
			name:  "parentheses override multiplication",
			input: "(x + y) * z",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "x"},
					Op: "+",
					Y:  &dupher.IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &dupher.IdentNode{Name: "z"},
			},
		},
		{
			name:  "multiplication binds tighter than addition",
			input: "x + y * z + w",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "x"},
					Op: "+",
					Y: &dupher.BinaryExprNode{
						X:  &dupher.IdentNode{Name: "y"},
						Op: "*",
						Y:  &dupher.IdentNode{Name: "z"},
					},
				},
				Op: "+",
				Y:  &dupher.IdentNode{Name: "w"},
			},
		},
		{
			name:  "logical and binds tighter than logical or",
			input: "x || y && z",
			want: &dupher.BinaryExprNode{
				X:  &dupher.IdentNode{Name: "x"},
				Op: "||",
				Y: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "y"},
					Op: "&&",
					Y:  &dupher.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison binds tighter than logical and",
			input: "x < y && z > w",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "x"},
					Op: "<",
					Y:  &dupher.IdentNode{Name: "y"},
				},
				Op: "&&",
				Y: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "z"},
					Op: ">",
					Y:  &dupher.IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "complex expression",
			input: "x + y * z == w && a || b",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X: &dupher.BinaryExprNode{
						X: &dupher.BinaryExprNode{
							X:  &dupher.IdentNode{Name: "x"},
							Op: "+",
							Y: &dupher.BinaryExprNode{
								X:  &dupher.IdentNode{Name: "y"},
								Op: "*",
								Y:  &dupher.IdentNode{Name: "z"},
							},
						},
						Op: "==",
						Y:  &dupher.IdentNode{Name: "w"},
					},
					Op: "&&",
					Y:  &dupher.IdentNode{Name: "a"},
				},
				Op: "||",
				Y:  &dupher.IdentNode{Name: "b"},
			},
		},
		{
			name:  "parentheses simple grouping",
			input: "(x)",
			want:  &dupher.IdentNode{Name: "x"},
		},
		{
			name:  "parentheses nested grouping",
			input: "((x + y) * z)",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "x"},
					Op: "+",
					Y:  &dupher.IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &dupher.IdentNode{Name: "z"},
			},
		},
		{
			name:  "parentheses mixed with operations",
			input: "(x + y) * (z - w)",
			want: &dupher.BinaryExprNode{
				X: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "x"},
					Op: "+",
					Y:  &dupher.IdentNode{Name: "y"},
				},
				Op: "*",
				Y: &dupher.BinaryExprNode{
					X:  &dupher.IdentNode{Name: "z"},
					Op: "-",
					Y:  &dupher.IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "parentheses with function calls",
			input: "foo((x + y), z)",
			want: &dupher.CallExprNode{
				Fun: "foo",
				Args: []dupher.ExprNode{
					&dupher.BinaryExprNode{
						X:  &dupher.IdentNode{Name: "x"},
						Op: "+",
						Y:  &dupher.IdentNode{Name: "y"},
					},
					&dupher.IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "parentheses with channel receive",
			input: "(<-ch) + x",
			want: &dupher.BinaryExprNode{
				X: &dupher.ChanRecvNode{
					Chan: "ch",
				},
				Op: "+",
				Y:  &dupher.IdentNode{Name: "x"},
			},
		},
		{
			name:  "duration multiplication int * time.Duration",
			input: "5 * time.Second",
			want: &dupher.BinaryExprNode{
				X:  &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "5"},
				Op: "*",
				Y:  &dupher.BasicLitNode{Kind: dupher.LIT_DURATION, Value: "time.Second"},
			},
		},
		{
			name:  "duration multiplication time.Duration * int",
			input: "time.Millisecond * 100",
			want: &dupher.BinaryExprNode{
				X: &dupher.BasicLitNode{
					Kind:  dupher.LIT_DURATION,
					Value: "time.Millisecond",
				},
				Op: "*",
				Y:  &dupher.BasicLitNode{Kind: dupher.LIT_INT, Value: "100"},
			},
		},
		{
			name:  "package call no args",
			input: "prelude.Sleep()",
			want: &dupher.CallExprNode{
				Package: "prelude",
				Fun:     "Sleep",
				Args:    nil,
			},
		},
		{
			name:  "package call with args",
			input: `prelude.HttpListen("GET", "/path")`,
			want: &dupher.CallExprNode{
				Package: "prelude",
				Fun:     "HttpListen",
				Args: []dupher.ExprNode{
					&dupher.BasicLitNode{
						Kind:  dupher.LIT_STRING,
						Value: "GET",
					},
					&dupher.BasicLitNode{
						Kind:  dupher.LIT_STRING,
						Value: "/path",
					},
				},
			},
		},
		{
			name:  "package call with type param",
			input: "prelude.JsonUnmarshal[[]int](data)",
			want: &dupher.CallExprNode{
				Package: "prelude",
				Fun:     "JsonUnmarshal",
				TypeParam: &dupher.SliceTypeNode{
					Elem: &dupher.BasicTypeNode{Name: "int"},
				},
				Args: []dupher.ExprNode{
					&dupher.IdentNode{Name: "data"},
				},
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

	unwrapType := func(prog *dupher.ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return nil
		}
		funcDecl, ok := prog.Decls[0].(*dupher.FuncDeclNode)
		if !ok || len(funcDecl.Body.Stmts) == 0 {
			return nil
		}
		varDecl, ok := funcDecl.Body.Stmts[0].(*dupher.VarDeclNode)
		if !ok {
			return nil
		}
		return varDecl.Type
	}

	tests := []parseTestCase{
		{
			name:  "int type",
			input: "int",
			want:  &dupher.BasicTypeNode{Name: "int"},
		},
		{
			name:  "bool type",
			input: "bool",
			want:  &dupher.BasicTypeNode{Name: "bool"},
		},
		{
			name:  "string type",
			input: "string",
			want:  &dupher.BasicTypeNode{Name: "string"},
		},
		{
			name:  "float64 type",
			input: "float64",
			want:  &dupher.BasicTypeNode{Name: "float64"},
		},
		{
			name:  "sync.Mutex type",
			input: "sync.Mutex",
			want:  &dupher.BasicTypeNode{Name: "sync.Mutex"},
		},
		{
			name:  "sync.WaitGroup type",
			input: "sync.WaitGroup",
			want:  &dupher.BasicTypeNode{Name: "sync.WaitGroup"},
		},
		{
			name:  "time.Duration type",
			input: "time.Duration",
			want:  &dupher.BasicTypeNode{Name: "time.Duration"},
		},
		{
			name:  "channel type",
			input: "chan int",
			want:  &dupher.ChanTypeNode{Elem: &dupher.BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested channel type",
			input: "chan chan bool",
			want: &dupher.ChanTypeNode{
				Elem: &dupher.ChanTypeNode{Elem: &dupher.BasicTypeNode{Name: "bool"}},
			},
		},
		{
			name:  "slice type",
			input: "[]int",
			want:  &dupher.SliceTypeNode{Elem: &dupher.BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested slice type",
			input: "[][]bool",
			want: &dupher.SliceTypeNode{
				Elem: &dupher.SliceTypeNode{Elem: &dupher.BasicTypeNode{Name: "bool"}},
			},
		},
		{
			name:  "slice of channels",
			input: "[]chan string",
			want: &dupher.SliceTypeNode{
				Elem: &dupher.ChanTypeNode{Elem: &dupher.BasicTypeNode{Name: "string"}},
			},
		},
		{
			name:  "user-defined type",
			input: "MyStruct",
			want:  &dupher.UserTypeNode{Name: "MyStruct"},
		},
		{
			name:  "imported type",
			input: "http.Client",
			want:  &dupher.UserTypeNode{Name: "http.Client"},
		},
		{
			name:  "map type",
			input: "map[string]int",
			want: &dupher.MapTypeNode{
				Key:   &dupher.BasicTypeNode{Name: "string"},
				Value: &dupher.BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "map type with slice value",
			input: "map[string][]int",
			want: &dupher.MapTypeNode{
				Key:   &dupher.BasicTypeNode{Name: "string"},
				Value: &dupher.SliceTypeNode{Elem: &dupher.BasicTypeNode{Name: "int"}},
			},
		},
		{
			name:  "slice of user type",
			input: "[]Person",
			want:  &dupher.SliceTypeNode{Elem: &dupher.UserTypeNode{Name: "Person"}},
		},
		{
			name:  "channel of user type",
			input: "chan Message",
			want:  &dupher.ChanTypeNode{Elem: &dupher.UserTypeNode{Name: "Message"}},
		},
		{
			name:  "tuple type with two types",
			input: "(int, string)",
			want: &dupher.TupleTypeNode{
				Types: []dupher.TypeNode{
					&dupher.BasicTypeNode{Name: "int"},
					&dupher.BasicTypeNode{Name: "string"},
				},
			},
		},
		{
			name:  "tuple type with three types",
			input: "([]byte, error, bool)",
			want: &dupher.TupleTypeNode{
				Types: []dupher.TypeNode{
					&dupher.SliceTypeNode{Elem: &dupher.BasicTypeNode{Name: "byte"}},
					&dupher.BasicTypeNode{Name: "error"},
					&dupher.BasicTypeNode{Name: "bool"},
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
	tests := []parseErrorTestCase{
		{
			name:          "missing package keyword",
			input:         "main",
			expectedError: "expected 'package'",
			errorLine:     1,
		},
		{
			name:          "missing package name",
			input:         "package",
			expectedError: "expected identifier",
			errorLine:     1,
		},
		{
			name:          "missing import keyword",
			input:         "package main\n\"fmt\"",
			expectedError: "expected",
			errorLine:     2,
		},
		{
			name:          "import group missing open paren",
			input:         "package main\nimport \"fmt\")",
			expectedError: "expected",
			errorLine:     2,
		},
		{
			name:          "import group missing close paren",
			input:         "package main\nimport (\n\"fmt\"",
			expectedError: "expected ')'",
			errorLine:     3,
		},
		{
			name:          "invalid import spec",
			input:         "package main\nimport 123",
			expectedError: "expected",
			errorLine:     2,
		},
		{
			name:          "missing func keyword",
			input:         "package main\nmain() {}",
			expectedError: "expected",
			errorLine:     2,
		},
		{
			name:          "invalid function declaration",
			input:         "package main\nfunc () {}",
			expectedError: "expected identifier",
			errorLine:     2,
		},
		{
			name:          "missing open paren in func params",
			input:         "package main\nfunc test) {}",
			expectedError: "expected '('",
			errorLine:     2,
		},
		{
			name:          "missing close paren in func params",
			input:         "package main\nfunc test( {}",
			expectedError: "expected identifier",
			errorLine:     2,
		},
		{
			name:          "missing opening brace",
			input:         "package main\nfunc test() }",
			expectedError: "expected type",
			errorLine:     2,
		},
		{
			name:          "missing closing brace",
			input:         "package main\nfunc test() {",
			expectedError: "expected '}'",
			errorLine:     2,
		},
		{
			name:          "missing type in var decl",
			input:         "package main\nfunc test() {\nvar x\n}",
			expectedError: "expected type",
			errorLine:     4,
		},
		{
			name:          "missing close bracket in slice type",
			input:         "package main\nfunc test() {\nvar x [int\n}",
			expectedError: "expected ']'",
			errorLine:     3,
		},
		{
			name:          "go statement without call",
			input:         "package main\nfunc test() {\ngo x\n}",
			expectedError: "go statement requires a function call",
			errorLine:     4,
		},
		{
			name:          "missing walrus in range",
			input:         "package main\nfunc test() {\nfor i = range x {\n}\n}",
			expectedError: "expected '{'",
			errorLine:     3,
		},
		{
			name:          "missing range keyword",
			input:         "package main\nfunc test() {\nfor i := x {\n}\n}",
			expectedError: "expected 'range'",
			errorLine:     3,
		},
		{
			name:          "missing colon in case",
			input:         "package main\nfunc test() {\nswitch x {\ncase 1\n}\n}",
			expectedError: "expected ':'",
			errorLine:     5,
		},
		{
			name:          "missing colon in default",
			input:         "package main\nfunc test() {\nswitch x {\ndefault\n}\n}",
			expectedError: "expected ':'",
			errorLine:     5,
		},
		{
			name:          "invalid select case operation",
			input:         "package main\nfunc test() {\nselect {\ncase x:\n}\n}",
			expectedError: "expected channel operation",
			errorLine:     4,
		},
		{
			name:          "missing channel after recv in select",
			input:         "package main\nfunc test() {\nselect {\ncase x := <- :\n}\n}",
			expectedError: "expected channel identifier after <-",
			errorLine:     4,
		},
		{
			name:          "missing channel after recv",
			input:         "package main\nfunc test() {\n<- + x\n}",
			expectedError: "expected channel identifier after <-",
			errorLine:     3,
		},
		{
			name:          "invalid token in expression",
			input:         "package main\nfunc test() {\n@\n}",
			expectedError: "unexpected token",
			errorLine:     3,
		},
		{
			name:          "missing close paren in expression",
			input:         "package main\nfunc test() {\n(x\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "missing close paren in call",
			input:         "package main\nfunc test() {\nfoo(\n}",
			expectedError: "unexpected token",
			errorLine:     4,
		},
		{
			name:          "missing chan in make",
			input:         "package main\nfunc test() {\nmake(int)\n}",
			expectedError: "expected 'chan' after 'make('",
			errorLine:     3,
		},
		{
			name:          "missing open bracket in slice literal",
			input:         "package main\nfunc test() {\n]int{}\n}",
			expectedError: "expected",
			errorLine:     3,
		},
		{
			name:          "missing close bracket in slice literal",
			input:         "package main\nfunc test() {\n[int{}\n}",
			expectedError: "expected ']'",
			errorLine:     3,
		},
		{
			name:          "missing open brace in slice literal",
			input:         "package main\nfunc test() {\n[]int}\n}",
			expectedError: "expected '{'",
			errorLine:     3,
		},
		{
			name:          "missing close brace in slice literal",
			input:         "package main\nfunc test() {\n[]int{\n}",
			expectedError: "expected '}'",
			errorLine:     4,
		},
		{
			name:          "invalid literal",
			input:         "package main\nfunc test() {\nvar x int = var\n}",
			expectedError: "unexpected token",
			errorLine:     3,
		},
		{
			name:          "expected func declaration at top level",
			input:         "package main\nvar x int",
			expectedError: "expected func declaration",
			errorLine:     2,
		},
		{
			name:          "expected = or := after identifier list",
			input:         "package main\nfunc test() {\na, b\n}",
			expectedError: "expected = or := after identifier list",
			errorLine:     4,
		},
		{
			name:          "expected duration unit after time.",
			input:         "package main\nfunc test() {\ntime. + x\n}",
			expectedError: "expected duration unit after time.",
			errorLine:     3,
		},
		{
			name:          "unknown duration unit",
			input:         "package main\nfunc test() {\ntime.InvalidUnit\n}",
			expectedError: "unknown duration unit",
			errorLine:     3,
		},
		{
			name:          "package call missing function name",
			input:         "package main\nfunc test() {\npkg.123()\n}",
			expectedError: "expected identifier",
			errorLine:     3,
		},
		{
			name:          "package call missing open paren no type param",
			input:         "package main\nfunc test() {\npkg.Foo + 1\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "package call missing close bracket",
			input:         "package main\nfunc test() {\npkg.Foo[int(data)\n}",
			expectedError: "expected ']'",
			errorLine:     3,
		},
		{
			name:          "package call invalid type param",
			input:         "package main\nfunc test() {\npkg.Foo[)(data)\n}",
			expectedError: "expected type",
			errorLine:     3,
		},
		{
			name:          "package call missing open paren after type param",
			input:         "package main\nfunc test() {\npkg.Foo[int]data)\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "package call missing close paren",
			input:         "package main\nfunc test() {\npkg.Foo[int](data\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "package call no type param missing close paren",
			input:         "package main\nfunc test() {\npkg.Foo(data\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "tuple assignment with invalid RHS",
			input:         "package main\nfunc test() {\na, b = @\n}",
			expectedError: "unexpected token",
			errorLine:     3,
		},
		{
			name:          "tuple short var with invalid RHS",
			input:         "package main\nfunc test() {\nx, y := @\n}",
			expectedError: "unexpected token",
			errorLine:     3,
		},
		{
			name:          "add task group missing open paren",
			input:         "package main\nfunc test() {\nwg.Add worker())\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "add task group missing close paren",
			input:         "package main\nfunc test() {\nwg.Add(worker()\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "done task group missing open paren",
			input:         "package main\nfunc test() {\nwg.Done)\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "done task group missing close paren",
			input:         "package main\nfunc test() {\nwg.Done(\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "lock missing open paren",
			input:         "package main\nfunc test() {\nmu.Lock)\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "lock missing close paren",
			input:         "package main\nfunc test() {\nmu.Lock(\n}",
			expectedError: "expected ')'",
			errorLine:     4,
		},
		{
			name:          "unlock missing open paren",
			input:         "package main\nfunc test() {\nmu.Unlock)\n}",
			expectedError: "expected '('",
			errorLine:     3,
		},
		{
			name:          "unlock missing close paren",
			input:         "package main\nfunc test() {\nmu.Unlock(\n}",
			expectedError: "expected ')'",
			errorLine:     4,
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
			input: `package main
func test() {
	x = @
}`,
			expectedError: "unexpected token",
		},
	}

	runTestTable(t, tests, func(t *testing.T, tt parseErrorTestCase) {
		runParserErrorTest(t, tt)
	})

	tokens := dupher.Tokenize(tests[0].input)
	_, err := dupher.Parse(tokens, tests[0].input)

	parseErr := err.(*transpilers.ParseError)
	errStr := parseErr.Error()

	if !strings.Contains(errStr, "^") {
		t.Errorf("Error string doesn't contain position marker (^)")
	}

	if !strings.Contains(errStr, "x = @") {
		t.Errorf("Error string doesn't contain the problematic line")
	}

}
