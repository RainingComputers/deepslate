package dupher

import (
	"strings"
	"testing"
)

func TestPackageDecl(t *testing.T) {
	tests := []ParseTestCase{
		{
			name:  "simple package declaration",
			input: "package main",
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{},
				Decls:       []DeclNode{},
			},
		},
		{
			name:  "package with custom name",
			input: "package mypackage",
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "mypackage"},
				Imports:     []ImportDeclNode{},
				Decls:       []DeclNode{},
			},
		},
	}

	runParserTests(t, tests, nil, nil)
}

func TestImports(t *testing.T) {
	tests := []ParseTestCase{
		{
			name: "single import",
			input: `package main
import "fmt"`,
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{{Specs: []string{"fmt"}}},
				Decls:       []DeclNode{},
			},
		},
		{
			name: "multiple single imports",
			input: `package main
import "fmt"
import "strings"`,
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports: []ImportDeclNode{
					{Specs: []string{"fmt"}},
					{Specs: []string{"strings"}},
				},
				Decls: []DeclNode{},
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
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{{Specs: []string{"fmt", "strings", "io"}}},
				Decls:       []DeclNode{},
			},
		},
		{
			name:  "no imports",
			input: "package main",
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{},
				Decls:       []DeclNode{},
			},
		},
	}

	runParserTests(t, tests, nil, nil)
}

func TestFuncDecl(t *testing.T) {
	tests := []ParseTestCase{
		{
			name: "function with no params and no return",
			input: `package main
func foo() {
}`,
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{},
				Decls: []DeclNode{
					&FuncDeclNode{
						Name:   "foo",
						Params: nil,
						Body:   BlockNode{Stmts: []StmtNode{}},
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
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{},
				Decls: []DeclNode{
					&FuncDeclNode{
						Name: "add",
						Params: []ParamNode{
							{Name: "x", Type: &BasicTypeNode{Name: "int"}},
							{Name: "y", Type: &BasicTypeNode{Name: "int"}},
						},
						Result: &BasicTypeNode{Name: "int"},
						Body: BlockNode{
							Stmts: []StmtNode{
								&ReturnStmtNode{Result: &IdentNode{Name: "x"}},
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
			want: &ProgramNode{
				PackageDecl: &PackageDeclNode{Name: "main"},
				Imports:     []ImportDeclNode{},
				Decls: []DeclNode{
					&FuncDeclNode{
						Name: "print",
						Params: []ParamNode{
							{Name: "msg", Type: &BasicTypeNode{Name: "string"}},
						},
						Body: BlockNode{Stmts: []StmtNode{}},
					},
				},
			},
		},
	}

	runParserTests(t, tests, nil, nil)
}

func TestStatements(t *testing.T) {
	wrapStmt := func(input string) string {
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapStmt := func(prog *ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []StmtNode{}
		}

		funcDecl, ok := prog.Decls[0].(*FuncDeclNode)
		if !ok {
			return []StmtNode{}
		}

		return funcDecl.Body.Stmts
	}

	tests := []ParseTestCase{
		{
			name:  "go statement",
			input: "go foo()",
			want: []StmtNode{
				&GoStmtNode{Call: CallExprNode{Fun: "foo", Args: nil}},
			},
		},
		{
			name:  "send statement with channel",
			input: "ch <- 42",
			want: []StmtNode{
				&SendStmtNode{
					Chan:  "ch",
					Value: &BasicLitNode{Kind: LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "assignment statement",
			input: "x = 10",
			want: []StmtNode{
				&AssignStmtNode{
					Lhs: "x",
					Rhs: &BasicLitNode{Kind: LIT_INT, Value: "10"},
				},
			},
		},
		{
			name:  "channel receive as expression statement",
			input: "<-ch",
			want: []StmtNode{
				&ExprStmtNode{
					X: &ChanRecvNode{
						Chan: "ch",
					},
				},
			},
		},
		{
			name: "if statement without else",
			input: `if x {
}`,
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "x"},
					Then: BlockNode{Stmts: []StmtNode{}},
				},
			},
		},
		{
			name: "if statement with else",
			input: `if x {
} else {
}`,
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "x"},
					Then: BlockNode{Stmts: []StmtNode{}},
					Else: &BlockNode{Stmts: []StmtNode{}},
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
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "x"},
					Then: BlockNode{Stmts: []StmtNode{
						&VarDeclNode{
							Name: "a",
							Type: &BasicTypeNode{Name: "int"},
							Init: &BasicLitNode{Kind: LIT_INT, Value: "1"},
						},
					}},
					Else: &BlockNode{Stmts: []StmtNode{
						&IfStmtNode{
							Cond: &IdentNode{Name: "y"},
							Then: BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "b",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "2"},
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
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "x"},
					Then: BlockNode{Stmts: []StmtNode{
						&VarDeclNode{
							Name: "a",
							Type: &BasicTypeNode{Name: "int"},
							Init: &BasicLitNode{Kind: LIT_INT, Value: "1"},
						},
					}},
					Else: &BlockNode{Stmts: []StmtNode{
						&IfStmtNode{
							Cond: &IdentNode{Name: "y"},
							Then: BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "b",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "2"},
								},
							}},
							Else: &BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "c",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "3"},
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
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "a"},
					Then: BlockNode{Stmts: []StmtNode{
						&IfStmtNode{
							Cond: &IdentNode{Name: "b"},
							Then: BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "x",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "1"},
								},
							}},
							Else: &BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "y",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "2"},
								},
							}},
						},
					}},
					Else: &BlockNode{Stmts: []StmtNode{
						&VarDeclNode{
							Name: "z",
							Type: &BasicTypeNode{Name: "int"},
							Init: &BasicLitNode{Kind: LIT_INT, Value: "3"},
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
			want: []StmtNode{
				&IfStmtNode{
					Cond: &IdentNode{Name: "x"},
					Then: BlockNode{Stmts: []StmtNode{
						&VarDeclNode{
							Name: "a",
							Type: &BasicTypeNode{Name: "int"},
							Init: &BasicLitNode{Kind: LIT_INT, Value: "1"},
						},
					}},
					Else: &BlockNode{Stmts: []StmtNode{
						&IfStmtNode{
							Cond: &IdentNode{Name: "y"},
							Then: BlockNode{Stmts: []StmtNode{
								&VarDeclNode{
									Name: "b",
									Type: &BasicTypeNode{Name: "int"},
									Init: &BasicLitNode{Kind: LIT_INT, Value: "2"},
								},
							}},
							Else: &BlockNode{Stmts: []StmtNode{
								&IfStmtNode{
									Cond: &IdentNode{Name: "z"},
									Then: BlockNode{Stmts: []StmtNode{
										&VarDeclNode{
											Name: "c",
											Type: &BasicTypeNode{Name: "int"},
											Init: &BasicLitNode{
												Kind:  LIT_INT,
												Value: "3",
											},
										},
									}},
									Else: &BlockNode{Stmts: []StmtNode{
										&VarDeclNode{
											Name: "d",
											Type: &BasicTypeNode{Name: "int"},
											Init: &BasicLitNode{
												Kind:  LIT_INT,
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
			want: []StmtNode{
				&ForStmtNode{
					Cond: &IdentNode{Name: "x"},
					Body: BlockNode{Stmts: []StmtNode{}},
				},
			},
		},
		{
			name: "infinite for loop",
			input: `for {
}`,
			want: []StmtNode{
				&ForStmtNode{
					Body: BlockNode{Stmts: []StmtNode{}},
				},
			},
		},
		{
			name: "for range with single var",
			input: `for i := range items {
}`,
			want: []StmtNode{
				&ForStmtNode{
					Range: &RangeClauseNode{
						Key: "i",
						X:   &IdentNode{Name: "items"},
					},
					Body: BlockNode{Stmts: []StmtNode{}},
				},
			},
		},
		{
			name: "for range with two vars",
			input: `for k, v := range items {
}`,
			want: []StmtNode{
				&ForStmtNode{
					Range: &RangeClauseNode{
						Key:   "k",
						Value: func() *string { s := "v"; return &s }(),
						X:     &IdentNode{Name: "items"},
					},
					Body: BlockNode{Stmts: []StmtNode{}},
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
			want: []StmtNode{
				&SwitchStmtNode{
					Tag: &IdentNode{Name: "x"},
					Cases: []CaseClauseNode{
						{X: &BasicLitNode{Kind: LIT_INT, Value: "1"}, Body: []StmtNode{}},
						{X: &BasicLitNode{Kind: LIT_INT, Value: "2"}, Body: []StmtNode{}},
						{Default: true, Body: []StmtNode{}},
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
			want: []StmtNode{
				&SelectStmtNode{
					Cases: []SelectCaseNode{
						{Op: &ChanRecvOpNode{Chan: "ch"}, Body: []StmtNode{}},
						{
							Op: &ChanSendOpNode{
								Chan:  "ch",
								Value: &BasicLitNode{Kind: LIT_INT, Value: "42"},
							},
							Body: []StmtNode{},
						},
						{
							Op:   &ChanRecvAssignOpNode{Name: "x", Chan: "ch2"},
							Body: []StmtNode{},
						},
						{Default: true, Body: []StmtNode{}},
					},
				},
			},
		},
		{
			name:  "return without value",
			input: "return",
			want: []StmtNode{
				&ReturnStmtNode{},
			},
		},
		{
			name:  "return with value",
			input: "return 42",
			want: []StmtNode{
				&ReturnStmtNode{Result: &BasicLitNode{Kind: LIT_INT, Value: "42"}},
			},
		},
	}

	runParserTests(t, tests, wrapStmt, unwrapStmt)
}

func TestVarDecl(t *testing.T) {
	wrapStmt := func(input string) string {
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapStmt := func(prog *ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return []StmtNode{}
		}
		funcDecl, ok := prog.Decls[0].(*FuncDeclNode)
		if !ok {
			return []StmtNode{}
		}
		return funcDecl.Body.Stmts
	}

	tests := []ParseTestCase{
		{
			name:  "var declaration without init",
			input: "var x int",
			want: []StmtNode{
				&VarDeclNode{Name: "x", Type: &BasicTypeNode{Name: "int"}},
			},
		},
		{
			name:  "var declaration with init",
			input: "var x int = 42",
			want: []StmtNode{
				&VarDeclNode{
					Name: "x",
					Type: &BasicTypeNode{Name: "int"},
					Init: &BasicLitNode{Kind: LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "multiple var declarations",
			input: "var x int\nvar y bool = true\nvar z string = \"hello\"",
			want: []StmtNode{
				&VarDeclNode{Name: "x", Type: &BasicTypeNode{Name: "int"}},
				&VarDeclNode{
					Name: "y",
					Type: &BasicTypeNode{Name: "bool"},
					Init: &BasicLitNode{Kind: LIT_BOOL, Value: "true"},
				},
				&VarDeclNode{
					Name: "z",
					Type: &BasicTypeNode{Name: "string"},
					Init: &BasicLitNode{Kind: LIT_STRING, Value: "hello"},
				},
			},
		},
		{
			name:  "var with channel type",
			input: "var ch chan int",
			want: []StmtNode{
				&VarDeclNode{
					Name: "ch",
					Type: &ChanTypeNode{Elem: &BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with int type",
			input: "var m int",
			want: []StmtNode{
				&VarDeclNode{
					Name: "m",
					Type: &BasicTypeNode{Name: "int"},
				},
			},
		},
		{
			name:  "var with slice type",
			input: "var items []int",
			want: []StmtNode{
				&VarDeclNode{
					Name: "items",
					Type: &SliceTypeNode{Elem: &BasicTypeNode{Name: "int"}},
				},
			},
		},
		{
			name:  "var with nested slice type",
			input: "var matrix [][]string",
			want: []StmtNode{
				&VarDeclNode{
					Name: "matrix",
					Type: &SliceTypeNode{
						Elem: &SliceTypeNode{
							Elem: &BasicTypeNode{Name: "string"},
						},
					},
				},
			},
		},
		{
			name:  "var with user-defined type",
			input: "var person Person",
			want: []StmtNode{
				&VarDeclNode{
					Name: "person",
					Type: &UserTypeNode{Name: "Person"},
				},
			},
		},
		{
			name:  "var with imported type",
			input: "var client http.Client",
			want: []StmtNode{
				&VarDeclNode{
					Name: "client",
					Type: &UserTypeNode{Name: "http.Client"},
				},
			},
		},
		{
			name:  "short var decl",
			input: "x := 42",
			want: []StmtNode{
				&ShortVarDeclNode{
					Name: "x",
					Init: &BasicLitNode{Kind: LIT_INT, Value: "42"},
				},
			},
		},
	}

	runParserTests(t, tests, wrapStmt, unwrapStmt)
}

func TestExpressions(t *testing.T) {
	wrapExpr := func(input string) string {
		return "package main\nfunc test() {\n" + input + "\n}"
	}

	unwrapExpr := func(prog *ProgramNode) interface{} {
		funcDecl, ok := prog.Decls[0].(*FuncDeclNode)
		if !ok {
			return nil
		}

		if len(funcDecl.Body.Stmts) != 1 {
			return nil
		}

		exprStmt, ok := funcDecl.Body.Stmts[0].(*ExprStmtNode)
		if !ok {
			return nil
		}

		return exprStmt.X
	}

	tests := []ParseTestCase{
		{
			name:  "identifier",
			input: "x",
			want:  &IdentNode{Name: "x"},
		},
		{
			name:  "int literal",
			input: "42",
			want:  &BasicLitNode{Kind: LIT_INT, Value: "42"},
		},
		{
			name:  "float literal",
			input: "3.14",
			want:  &BasicLitNode{Kind: LIT_FLOAT, Value: "3.14"},
		},
		{
			name:  "string literal",
			input: `"hello"`,
			want:  &BasicLitNode{Kind: LIT_STRING, Value: "hello"},
		},
		{
			name:  "bool true",
			input: "true",
			want:  &BasicLitNode{Kind: LIT_BOOL, Value: "true"},
		},
		{
			name:  "bool false",
			input: "false",
			want:  &BasicLitNode{Kind: LIT_BOOL, Value: "false"},
		},
		{
			name:  "binary expr add",
			input: "x + y",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "+",
				Y:  &IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr multiply",
			input: "x * y",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "*",
				Y:  &IdentNode{Name: "y"},
			},
		},
		{
			name:  "binary expr precedence",
			input: "x + y * z",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "+",
				Y: &BinaryExprNode{
					X:  &IdentNode{Name: "y"},
					Op: "*",
					Y:  &IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison equal",
			input: "x == y",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "==",
				Y:  &IdentNode{Name: "y"},
			},
		},
		{
			name:  "logical and",
			input: "x && y",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "&&",
				Y:  &IdentNode{Name: "y"},
			},
		},
		{
			name:  "unary not",
			input: "!x",
			want: &UnaryExprNode{
				Op: "!",
				X:  &IdentNode{Name: "x"},
			},
		},
		{
			name:  "unary minus",
			input: "-42",
			want: &UnaryExprNode{
				Op: "-",
				X:  &BasicLitNode{Kind: LIT_INT, Value: "42"},
			},
		},
		{
			name:  "channel receive",
			input: "x + (<-ch)",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "+",
				Y: &ChanRecvNode{
					Chan: "ch",
				},
			},
		},
		{
			name:  "function call no args",
			input: "foo()",
			want:  &CallExprNode{Fun: "foo", Args: nil},
		},
		{
			name:  "function call one arg",
			input: "foo(42)",
			want: &CallExprNode{
				Fun:  "foo",
				Args: []ExprNode{&BasicLitNode{Kind: LIT_INT, Value: "42"}},
			},
		},
		{
			name:  "function call multiple args",
			input: "foo(x, y, 42)",
			want: &CallExprNode{
				Fun: "foo",
				Args: []ExprNode{
					&IdentNode{Name: "x"},
					&IdentNode{Name: "y"},
					&BasicLitNode{Kind: LIT_INT, Value: "42"},
				},
			},
		},
		{
			name:  "make chan without size",
			input: "make(chan int)",
			want: &ChanExprNode{
				Type: &BasicTypeNode{Name: "int"},
			},
		},
		{
			name:  "make chan with size",
			input: "make(chan string, 10)",
			want: &ChanExprNode{
				Type: &BasicTypeNode{Name: "string"},
				Size: &BasicLitNode{Kind: LIT_INT, Value: "10"},
			},
		},
		{
			name:  "slice literal empty",
			input: "[]int{}",
			want: &SliceLiteralNode{
				Type:  &BasicTypeNode{Name: "int"},
				Elems: nil,
			},
		},
		{
			name:  "slice literal with elements",
			input: "[]int{1, 2, 3}",
			want: &SliceLiteralNode{
				Type: &BasicTypeNode{Name: "int"},
				Elems: []ExprNode{
					&BasicLitNode{Kind: LIT_INT, Value: "1"},
					&BasicLitNode{Kind: LIT_INT, Value: "2"},
					&BasicLitNode{Kind: LIT_INT, Value: "3"},
				},
			},
		},
		{
			name:  "parentheses override multiplication",
			input: "(x + y) * z",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X:  &IdentNode{Name: "x"},
					Op: "+",
					Y:  &IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &IdentNode{Name: "z"},
			},
		},
		{
			name:  "multiplication binds tighter than addition",
			input: "x + y * z + w",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X:  &IdentNode{Name: "x"},
					Op: "+",
					Y: &BinaryExprNode{
						X:  &IdentNode{Name: "y"},
						Op: "*",
						Y:  &IdentNode{Name: "z"},
					},
				},
				Op: "+",
				Y:  &IdentNode{Name: "w"},
			},
		},
		{
			name:  "logical and binds tighter than logical or",
			input: "x || y && z",
			want: &BinaryExprNode{
				X:  &IdentNode{Name: "x"},
				Op: "||",
				Y: &BinaryExprNode{
					X:  &IdentNode{Name: "y"},
					Op: "&&",
					Y:  &IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "comparison binds tighter than logical and",
			input: "x < y && z > w",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X:  &IdentNode{Name: "x"},
					Op: "<",
					Y:  &IdentNode{Name: "y"},
				},
				Op: "&&",
				Y: &BinaryExprNode{
					X:  &IdentNode{Name: "z"},
					Op: ">",
					Y:  &IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "complex expression",
			input: "x + y * z == w && a || b",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X: &BinaryExprNode{
						X: &BinaryExprNode{
							X:  &IdentNode{Name: "x"},
							Op: "+",
							Y: &BinaryExprNode{
								X:  &IdentNode{Name: "y"},
								Op: "*",
								Y:  &IdentNode{Name: "z"},
							},
						},
						Op: "==",
						Y:  &IdentNode{Name: "w"},
					},
					Op: "&&",
					Y:  &IdentNode{Name: "a"},
				},
				Op: "||",
				Y:  &IdentNode{Name: "b"},
			},
		},
		{
			name:  "parentheses simple grouping",
			input: "(x)",
			want:  &IdentNode{Name: "x"},
		},
		{
			name:  "parentheses nested grouping",
			input: "((x + y) * z)",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X:  &IdentNode{Name: "x"},
					Op: "+",
					Y:  &IdentNode{Name: "y"},
				},
				Op: "*",
				Y:  &IdentNode{Name: "z"},
			},
		},
		{
			name:  "parentheses mixed with operations",
			input: "(x + y) * (z - w)",
			want: &BinaryExprNode{
				X: &BinaryExprNode{
					X:  &IdentNode{Name: "x"},
					Op: "+",
					Y:  &IdentNode{Name: "y"},
				},
				Op: "*",
				Y: &BinaryExprNode{
					X:  &IdentNode{Name: "z"},
					Op: "-",
					Y:  &IdentNode{Name: "w"},
				},
			},
		},
		{
			name:  "parentheses with function calls",
			input: "foo((x + y), z)",
			want: &CallExprNode{
				Fun: "foo",
				Args: []ExprNode{
					&BinaryExprNode{
						X:  &IdentNode{Name: "x"},
						Op: "+",
						Y:  &IdentNode{Name: "y"},
					},
					&IdentNode{Name: "z"},
				},
			},
		},
		{
			name:  "parentheses with channel receive",
			input: "(<-ch) + x",
			want: &BinaryExprNode{
				X: &ChanRecvNode{
					Chan: "ch",
				},
				Op: "+",
				Y:  &IdentNode{Name: "x"},
			},
		},
	}

	runParserTests(t, tests, wrapExpr, unwrapExpr)
}

func TestAllTypes(t *testing.T) {
	wrapType := func(input string) string {
		return "package main\nfunc test() {\nvar x " + input + "\n}"
	}

	unwrapType := func(prog *ProgramNode) interface{} {
		if len(prog.Decls) == 0 {
			return nil
		}
		funcDecl, ok := prog.Decls[0].(*FuncDeclNode)
		if !ok || len(funcDecl.Body.Stmts) == 0 {
			return nil
		}
		varDecl, ok := funcDecl.Body.Stmts[0].(*VarDeclNode)
		if !ok {
			return nil
		}
		return varDecl.Type
	}

	tests := []ParseTestCase{
		{
			name:  "int type",
			input: "int",
			want:  &BasicTypeNode{Name: "int"},
		},
		{
			name:  "bool type",
			input: "bool",
			want:  &BasicTypeNode{Name: "bool"},
		},
		{
			name:  "string type",
			input: "string",
			want:  &BasicTypeNode{Name: "string"},
		},
		{
			name:  "float64 type",
			input: "float64",
			want:  &BasicTypeNode{Name: "float64"},
		},
		{
			name:  "sync.Mutex type",
			input: "sync.Mutex",
			want:  &BasicTypeNode{Name: "sync.Mutex"},
		},
		{
			name:  "sync.WaitGroup type",
			input: "sync.WaitGroup",
			want:  &BasicTypeNode{Name: "sync.WaitGroup"},
		},
		{
			name:  "channel type",
			input: "chan int",
			want:  &ChanTypeNode{Elem: &BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested channel type",
			input: "chan chan bool",
			want:  &ChanTypeNode{Elem: &ChanTypeNode{Elem: &BasicTypeNode{Name: "bool"}}},
		},
		{
			name:  "slice type",
			input: "[]int",
			want:  &SliceTypeNode{Elem: &BasicTypeNode{Name: "int"}},
		},
		{
			name:  "nested slice type",
			input: "[][]bool",
			want: &SliceTypeNode{
				Elem: &SliceTypeNode{Elem: &BasicTypeNode{Name: "bool"}},
			},
		},
		{
			name:  "slice of channels",
			input: "[]chan string",
			want: &SliceTypeNode{
				Elem: &ChanTypeNode{Elem: &BasicTypeNode{Name: "string"}},
			},
		},
		{
			name:  "user-defined type",
			input: "MyStruct",
			want:  &UserTypeNode{Name: "MyStruct"},
		},
		{
			name:  "imported type",
			input: "http.Client",
			want:  &UserTypeNode{Name: "http.Client"},
		},
		{
			name:  "slice of user type",
			input: "[]Person",
			want:  &SliceTypeNode{Elem: &UserTypeNode{Name: "Person"}},
		},
		{
			name:  "channel of user type",
			input: "chan Message",
			want:  &ChanTypeNode{Elem: &UserTypeNode{Name: "Message"}},
		},
	}

	runParserTests(t, tests, wrapType, unwrapType)
}

func TestCompletePrograms(t *testing.T) {
	tests := []ParseTestCase{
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

	runParserTests(t, tests, nil, nil)
}

func TestComplexNesting(t *testing.T) {
	tests := []ParseTestCase{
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

	runParserTests(t, tests, nil, nil)
}

func TestParseErrors(t *testing.T) {
	tests := []ParseTestCase{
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
	}

	runParserTests(t, tests, nil, nil)
}

func TestErrorFormatting(t *testing.T) {
	tests := []ParseTestCase{
		{
			name: "error formatting with caret",
			input: `package main
func test() {
	x = @
}`,
			wantErrMsg: "unexpected token",
		},
	}

	runParserTests(t, tests, nil, nil)

	_, err := Parse(tests[0].input)

	parseErr := err.(*ParseError)
	errStr := parseErr.Error()

	if !strings.Contains(errStr, "^") {
		t.Errorf("Error string doesn't contain position marker (^)")
	}

	if !strings.Contains(errStr, "x = @") {
		t.Errorf("Error string doesn't contain the problematic line")
	}

}

type ParseTestCase struct {
	name        string
	input       string
	want        any
	wantErr     bool
	wantErrMsg  string
	wantErrLine int
	wantErrCol  int
}

func runParserTests(
	t *testing.T,
	tests []ParseTestCase,
	wrap func(string) string,
	unwrap func(*ProgramNode) any,
) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			if wrap != nil {
				input = wrap(tt.input)
			}

			got, err := Parse(input)

			if tt.wantErr || tt.wantErrMsg != "" {
				if err == nil {
					t.Errorf("Expected error but got nil")
					return
				}

				parseErr, ok := err.(*ParseError)
				if !ok {
					t.Errorf("Expected ParseError, got %T", err)
					return
				}

				if tt.wantErrMsg != "" &&
					!strings.Contains(parseErr.Message, tt.wantErrMsg) {
					t.Errorf(
						"Error message = %q, want containing %q",
						parseErr.Message,
						tt.wantErrMsg,
					)
				}

				if tt.wantErrLine != 0 && parseErr.Line != tt.wantErrLine {
					t.Errorf("Error line = %d, want %d", parseErr.Line, tt.wantErrLine)
				}

				if tt.wantErrCol != 0 && parseErr.Column != tt.wantErrCol {
					t.Errorf("Error column = %d, want %d", parseErr.Column, tt.wantErrCol)
				}

				return
			}

			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			var actual any
			if unwrap != nil {
				actual = unwrap(got)
			} else {
				actual = got
			}

			if tt.want != nil && !isEqualWant(actual, tt.want) {
				t.Errorf("Got %v, want %v", actual, tt.want)
			}
		})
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
	case Node:
		if bv, ok := b.(Node); ok {
			return IsEqualNode(av, bv)
		}

	case []StmtNode:
		if bv, ok := b.([]StmtNode); ok {
			if len(av) != len(bv) {
				return false
			}

			for i := range av {
				if !IsEqualNode(av[i], bv[i]) {
					return false
				}
			}

			return true
		}
	}
	return false
}
