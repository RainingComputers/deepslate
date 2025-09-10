package dupher

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

type ParseError struct {
	Message string
	Line    int
	Column  int
	Source  string
}

func (e *ParseError) Error() string {
	if e.Source == "" {
		return fmt.Sprintf("line %d:%d: %s", e.Line, e.Column, e.Message)
	}

	lines := strings.Split(e.Source, "\n")
	if e.Line <= 0 || e.Line > len(lines) {
		return fmt.Sprintf("line %d:%d: %s", e.Line, e.Column, e.Message)
	}

	line := lines[e.Line-1]
	pointer := strings.Repeat(" ", e.Column-1) + "^"

	return fmt.Sprintf("line %d:%d: %s\n%s\n%s", e.Line, e.Column, e.Message, line, pointer)
}

type Token struct {
	Text string // TODO: use enum for equality checks
	Line int
	Col  int
}

type Parser struct {
	tokens   []Token
	tokenIdx int
	current  string
	line     int
	col      int
	source   string
	pos      int
}

func NewParser(r io.Reader) *Parser {
	buf := new(strings.Builder) // TODO: is this correct
	_, _ = io.Copy(buf, r)
	source := buf.String()

	p := &Parser{
		source: source,
	}
	p.tokenize()
	p.next()
	return p
}

func (p *Parser) tokenize() {
	data := []byte(p.source) // TODO: does this make a copy
	line := 1
	col := 1
	i := 0

	for i < len(data) {
		for i < len(data) && unicode.IsSpace(rune(data[i])) {
			if data[i] == '\n' {
				line++
				col = 1
			} else {
				col++
			}
			i++
		}

		if i >= len(data) {
			break
		}

		start := i
		startCol := col

		if data[i] == '"' {
			i++
			col++
			for i < len(data) && data[i] != '"' {
				if data[i] == '\n' {
					line++
					col = 1
				} else {
					col++
				}
				i++
			}
			if i < len(data) {
				i++
				col++
			}
			p.tokens = append(p.tokens, Token{string(data[start:i]), line, startCol})
		} else if i+1 < len(data) && data[i] == '<' && data[i+1] == '-' {
			i += 2
			col += 2
			p.tokens = append(p.tokens, Token{"<-", line, startCol})
		} else if i+1 < len(data) && data[i] == ':' && data[i+1] == '=' {
			i += 2
			col += 2
			p.tokens = append(p.tokens, Token{":=", line, startCol})
		} else if i+1 < len(data) && ((data[i] == '=' && data[i+1] == '=') ||
			(data[i] == '!' && data[i+1] == '=') ||
			(data[i] == '&' && data[i+1] == '&') ||
			(data[i] == '|' && data[i+1] == '|')) {
			i += 2
			col += 2
			p.tokens = append(p.tokens, Token{string(data[start:i]), line, startCol})
		} else if unicode.IsLetter(rune(data[i])) || data[i] == '_' {
			for i < len(data) && (unicode.IsLetter(rune(data[i])) || unicode.IsDigit(rune(data[i])) || data[i] == '_') {
				i++
				col++
			}
			p.tokens = append(p.tokens, Token{string(data[start:i]), line, startCol})
		} else if unicode.IsDigit(rune(data[i])) {
			for i < len(data) && unicode.IsDigit(rune(data[i])) {
				i++
				col++
			}
			if i < len(data) && data[i] == '.' && i+1 < len(data) && unicode.IsDigit(rune(data[i+1])) {
				i++
				col++
				for i < len(data) && unicode.IsDigit(rune(data[i])) {
					i++
					col++
				}
			}
			p.tokens = append(p.tokens, Token{string(data[start:i]), line, startCol})
		} else {
			i++
			col++
			p.tokens = append(p.tokens, Token{string(data[start:i]), line, startCol})
		}
	}
}

func (p *Parser) next() {
	if p.tokenIdx < len(p.tokens) {
		t := p.tokens[p.tokenIdx]
		p.current = t.Text
		p.line = t.Line
		p.col = t.Col
		p.tokenIdx++
		p.pos++
	} else {
		p.current = ""
	}
}

func (p *Parser) peek() string {
	return p.current
}

func (p *Parser) consume(s string) bool {
	if p.current == s {
		p.next()
		return true
	}

	return false
}

func (p *Parser) expect(s string) error {
	if !p.consume(s) {
		return p.error(fmt.Sprintf("expected '%s', got '%s'", s, p.current))
	}

	return nil
}

func (p *Parser) error(msg string) error {
	return &ParseError{
		Message: msg,
		Line:    p.line,
		Column:  p.col,
		Source:  p.source,
	}
}

func (p *Parser) Parse() (*ProgramNode, error) {
	return p.parseProgram()
}

func (p *Parser) parseProgram() (*ProgramNode, error) {
	prog := &ProgramNode{Position: p.pos}
	var err error

	prog.PackageDecl, err = p.parsePackageDecl()
	if err != nil {
		return nil, err
	}

	prog.Imports, err = p.parseImports()
	if err != nil {
		return nil, err
	}

	prog.Decls, err = p.parseDecls()
	if err != nil {
		return nil, err
	}

	return prog, nil
}

func (p *Parser) parsePackageDecl() (*PackageDeclNode, error) {
	if err := p.expect("package"); err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	return &PackageDeclNode{Name: name.Name, Position: name.Position}, nil
}

func (p *Parser) parseImports() ([]ImportDeclNode, error) {
	var imports []ImportDeclNode

	for p.peek() == "import" {
		imp, err := p.parseImportDecl()

		if err != nil {
			return nil, err
		}

		imports = append(imports, imp)
	}

	return imports, nil
}

func (p *Parser) parseImportDecl() (ImportDeclNode, error) {
	pos := p.pos

	if err := p.expect("import"); err != nil {
		return ImportDeclNode{}, err
	}

	specs, err := p.parseImportSpec()
	if err != nil {
		return ImportDeclNode{}, err
	}

	return ImportDeclNode{Specs: specs, Position: pos}, nil
}

func (p *Parser) parseImportSpec() ([]string, error) {
	if p.peek()[0] == '"' {
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}
		return []string{s}, nil
	}

	if err := p.expect("("); err != nil {
		return nil, err
	}

	specs, err := p.parseImportList()
	if err != nil {
		return nil, err
	}

	if err := p.expect(")"); err != nil {
		return nil, err
	}

	return specs, nil
}

func (p *Parser) parseImportList() ([]string, error) {
	var specs []string
	for p.peek() != ")" && p.peek() != "" {
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}
		specs = append(specs, s)
	}
	return specs, nil
}

func (p *Parser) parseDecls() ([]DeclNode, error) {
	var decls []DeclNode
	for p.peek() != "" {
		decl, err := p.parseDecl()
		if err != nil {
			return nil, err
		}
		decls = append(decls, decl)
	}
	return decls, nil
}

func (p *Parser) parseDecl() (DeclNode, error) {
	switch p.peek() {
	case "var":
		return p.parseVarDecl()
	case "func":
		return p.parseFuncDecl()
	default:
		return nil, p.error(fmt.Sprintf("expected declaration, got '%s'", p.peek()))
	}
}

func (p *Parser) parseVarDecl() (*VarDeclNode, error) {
	pos := p.pos

	if err := p.expect("var"); err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	var init ExprNode
	if p.consume("=") {
		init, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}

	return &VarDeclNode{Name: name.Name, Type: typ, Init: init, Position: pos}, nil
}

func (p *Parser) parseType() (TypeNode, error) {
	pos := p.pos
	switch p.peek() {
	case "int", "bool", "string", "float64":
		name := p.current
		p.next()
		return &BasicTypeNode{Name: name, Position: pos}, nil
	case "chan":
		p.next()
		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}
		return &ChanTypeNode{Elem: elem, Position: pos}, nil
	case "[":
		p.next()
		if err := p.expect("]"); err != nil {
			return nil, err
		}
		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}
		return &SliceTypeNode{Elem: elem, Position: pos}, nil
	default:
		if p.isIdent() {
			name := p.current
			p.next()
			
			if p.peek() == "." && p.tokenIdx < len(p.tokens) && p.isIdentAt(p.tokenIdx) {
				name += "."
				p.next()
				name += p.current
				p.next()
				
				if (name == "sync.Mutex" || name == "sync.WaitGroup") {
					return &BasicTypeNode{Name: name, Position: pos}, nil
				}
			}
			
			return &UserTypeNode{Name: name, Position: pos}, nil
		}
		return nil, p.error(fmt.Sprintf("expected type, got '%s'", p.peek()))
	}
}

func (p *Parser) parseFuncDecl() (*FuncDeclNode, error) {
	pos := p.pos

	if err := p.expect("func"); err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	if err := p.expect("("); err != nil {
		return nil, err
	}

	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}

	if err := p.expect(")"); err != nil {
		return nil, err
	}

	var result TypeNode
	if p.peek() != "{" {
		result, err = p.parseType()
		if err != nil {
			return nil, err
		}
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &FuncDeclNode{Name: name.Name, Params: params, Result: result, Body: body, Position: pos}, nil
}

func (p *Parser) parseParams() ([]*ParamNode, error) {
	if p.peek() == ")" {
		return nil, nil
	}
	return p.parseParamList()
}

func (p *Parser) parseParamList() ([]*ParamNode, error) {
	var params []*ParamNode

	param, err := p.parseParam()
	if err != nil {
		return nil, err
	}
	params = append(params, param)

	for p.consume(",") {
		param, err := p.parseParam()
		if err != nil {
			return nil, err
		}
		params = append(params, param)
	}

	return params, nil
}

func (p *Parser) parseParam() (*ParamNode, error) {
	pos := p.pos

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	return &ParamNode{Name: name.Name, Type: typ, Position: pos}, nil
}

func (p *Parser) parseBlock() (*BlockNode, error) {
	pos := p.pos

	if err := p.expect("{"); err != nil {
		return nil, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return nil, err
	}

	if err := p.expect("}"); err != nil {
		return nil, err
	}

	return &BlockNode{Stmts: stmts, Position: pos}, nil
}

func (p *Parser) parseStmts() ([]StmtNode, error) {
	var stmts []StmtNode
	for p.peek() != "}" && p.peek() != "" && p.peek() != "case" && p.peek() != "default" {
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, stmt)
	}
	return stmts, nil
}

func (p *Parser) parseStmt() (StmtNode, error) {
	pos := p.pos
	switch p.peek() {
	case "var":
		return p.parseVarDecl()
	case "go":
		return p.parseGoStmt()
	case "if":
		return p.parseIfStmt()
	case "for":
		return p.parseForStmt()
	case "switch":
		return p.parseSwitchStmt()
	case "select":
		return p.parseSelectStmt()
	case "return":
		return p.parseReturnStmt()
	default:
		if p.isIdent() {
			saved := p.current
			savedPos := p.pos
			savedLine := p.line
			savedCol := p.col
			p.next()

			if p.peek() == "=" {
				p.next()
				rhs, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				return &AssignStmtNode{Lhs: saved, Rhs: rhs, Position: savedPos}, nil
			} else if p.peek() == ":=" {
				p.next()
				rhs, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				return &ShortVarDeclNode{Name: saved, Init: rhs, Position: savedPos}, nil
			} else if p.peek() == "<-" {
				p.next()
				value, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				return &SendStmtNode{Chan: &IdentNode{Name: saved, Position: savedPos}, Value: value, Position: pos}, nil
			} else {
				p.current = saved
				p.pos = savedPos
				p.line = savedLine
				p.col = savedCol
				p.tokenIdx--
			}
		}

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ExprStmtNode{X: expr, Position: pos}, nil
	}
}

func (p *Parser) parseGoStmt() (*GoStmtNode, error) {
	pos := p.pos

	if err := p.expect("go"); err != nil {
		return nil, err
	}

	call, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &GoStmtNode{Call: call, Position: pos}, nil
}

func (p *Parser) parseIfStmt() (*IfStmtNode, error) {
	pos := p.pos

	if err := p.expect("if"); err != nil {
		return nil, err
	}

	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	then, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	var els *BlockNode
	if p.consume("else") {
		els, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}

	return &IfStmtNode{Cond: cond, Then: then, Else: els, Position: pos}, nil
}

func (p *Parser) parseForStmt() (*ForStmtNode, error) {
	pos := p.pos

	if err := p.expect("for"); err != nil {
		return nil, err
	}

	if p.peek() == "{" {
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		return &ForStmtNode{Body: body, Position: pos}, nil
	}

	if p.isIdent() {
		saved := p.current
		savedPos := p.pos
		savedLine := p.line
		savedCol := p.col
		savedIdx := p.tokenIdx
		p.next()

		if p.peek() == ":=" || (p.peek() == "," && p.peekAhead(2) == ":=") {
			p.current = saved
			p.pos = savedPos
			p.line = savedLine
			p.col = savedCol
			p.tokenIdx = savedIdx

			rangeClause, err := p.parseRangeClause()
			if err != nil {
				return nil, err
			}

			body, err := p.parseBlock()
			if err != nil {
				return nil, err
			}

			return &ForStmtNode{Range: rangeClause, Body: body, Position: pos}, nil
		}

		p.current = saved
		p.pos = savedPos
		p.line = savedLine
		p.col = savedCol
		p.tokenIdx = savedIdx
	}

	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ForStmtNode{Cond: cond, Body: body, Position: pos}, nil
}

func (p *Parser) parseSwitchStmt() (*SwitchStmtNode, error) {
	pos := p.pos

	if err := p.expect("switch"); err != nil {
		return nil, err
	}

	var tag ExprNode
	var err error
	if p.peek() != "{" {
		tag, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}

	if err := p.expect("{"); err != nil {
		return nil, err
	}

	cases, err := p.parseCases()
	if err != nil {
		return nil, err
	}

	if err := p.expect("}"); err != nil {
		return nil, err
	}

	return &SwitchStmtNode{Tag: tag, Cases: cases, Position: pos}, nil
}

func (p *Parser) parseSelectStmt() (*SelectStmtNode, error) {
	pos := p.pos

	if err := p.expect("select"); err != nil {
		return nil, err
	}

	if err := p.expect("{"); err != nil {
		return nil, err
	}

	cases, err := p.parseSelectCases()
	if err != nil {
		return nil, err
	}

	if err := p.expect("}"); err != nil {
		return nil, err
	}

	return &SelectStmtNode{Cases: cases, Position: pos}, nil
}

func (p *Parser) parseReturnStmt() (*ReturnStmtNode, error) {
	pos := p.pos

	if err := p.expect("return"); err != nil {
		return nil, err
	}

	if p.peek() == "}" || p.peek() == "" {
		return &ReturnStmtNode{Position: pos}, nil
	}

	result, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ReturnStmtNode{Result: result, Position: pos}, nil
}

func (p *Parser) parseRangeClause() (*RangeClauseNode, error) {
	pos := p.pos

	key, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	var value string
	if p.consume(",") {
		valueIdent, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		value = valueIdent.Name
	}

	if err := p.expect(":="); err != nil {
		return nil, err
	}

	if err := p.expect("range"); err != nil {
		return nil, err
	}

	x, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &RangeClauseNode{Key: key.Name, Value: value, X: x, Position: pos}, nil
}

func (p *Parser) parseCases() ([]*CaseClauseNode, error) {
	var cases []*CaseClauseNode
	for p.peek() == "case" || p.peek() == "default" {
		c, err := p.parseCase()
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}

func (p *Parser) parseCase() (*CaseClauseNode, error) {
	pos := p.pos

	if p.consume("default") {
		if err := p.expect(":"); err != nil {
			return nil, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return nil, err
		}

		return &CaseClauseNode{Default: true, Body: stmts, Position: pos}, nil
	}

	if err := p.expect("case"); err != nil {
		return nil, err
	}

	list, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if err := p.expect(":"); err != nil {
		return nil, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return nil, err
	}

	return &CaseClauseNode{List: list, Body: stmts, Position: pos}, nil
}

func (p *Parser) parseSelectCases() ([]*CaseClauseNode, error) {
	var cases []*CaseClauseNode
	for p.peek() == "case" || p.peek() == "default" {
		c, err := p.parseSelectCase()
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}

func (p *Parser) parseSelectCase() (*CaseClauseNode, error) {
	pos := p.pos

	if p.consume("default") {
		if err := p.expect(":"); err != nil {
			return nil, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return nil, err
		}

		return &CaseClauseNode{Default: true, Body: stmts, Position: pos}, nil
	}

	if err := p.expect("case"); err != nil {
		return nil, err
	}

	var chanOp ExprNode
	var err error

	if p.isIdent() {
		saved := p.current
		savedPos := p.pos
		p.next()

		if p.peek() == ":=" {
			p.next()
			if p.peek() == "<-" {
				p.next()
				ch, err := p.parseIdent()
				if err != nil {
					return nil, err
				}
				chanRecv := &ChanRecvNode{Chan: ch, Position: p.pos}
				chanOp = &ShortVarDeclNode{Name: saved, Init: chanRecv, Position: savedPos}
			} else {
				return nil, p.error("expected '<-' after ':=' in select case")
			}
		} else if p.peek() == "<-" {
			p.next()
			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			chanOp = &SendStmtNode{Chan: &IdentNode{Name: saved, Position: savedPos}, Value: value, Position: pos}
		} else {
			return nil, p.error("expected channel operation in select case")
		}
	} else if p.peek() == "<-" {
		chanOp, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	} else if p.peek() == "(" {

		chanOp, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	} else {
		return nil, p.error("expected channel operation in select case")
	}

	if err := p.expect(":"); err != nil {
		return nil, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return nil, err
	}

	return &CaseClauseNode{List: chanOp, Body: stmts, Position: pos}, nil
}

func (p *Parser) parseExpr() (ExprNode, error) {
	return p.parseBinaryExpr(0)
}

func (p *Parser) parseBinaryExpr(prec int) (ExprNode, error) {
	left, err := p.parseUnaryExpr()
	if err != nil {
		return nil, err
	}

	for {
		op := p.peek()
		if !p.isBinaryOp(op) {
			break
		}
		opPrec := p.precedence(op)
		if opPrec < prec {
			break
		}
		p.next()

		right, err := p.parseBinaryExpr(opPrec + 1)
		if err != nil {
			return nil, err
		}

		left = &BinaryExprNode{X: left, Op: op, Y: right, Position: left.Pos()}
	}

	return left, nil
}

func (p *Parser) parseUnaryExpr() (ExprNode, error) {
	pos := p.pos
	switch p.peek() {
	case "!":
		p.next()
		x, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		return &UnaryExprNode{Op: "!", X: x, Position: pos}, nil
	case "-":
		p.next()
		x, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		return &UnaryExprNode{Op: "-", X: x, Position: pos}, nil
	default:
		return p.parsePostfixExpr()
	}
}

func (p *Parser) parsePostfixExpr() (ExprNode, error) {
	expr, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}

	for {
		if p.peek() == "." {
			p.next()
			if !p.isIdent() {
				return nil, p.error("expected field name after '.'")
			}
			field := p.current
			p.next()
			expr = &SelectorNode{X: expr, Field: field, Position: expr.Pos()}
		} else if p.peek() == "(" {
			p.next()
			args, err := p.parseArgs()
			if err != nil {
				return nil, err
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			if sel, ok := expr.(*SelectorNode); ok {
				expr = &CallExprNode{Fun: sel.Field, Args: args, Position: expr.Pos()}
			} else if ident, ok := expr.(*IdentNode); ok {
				expr = &CallExprNode{Fun: ident.Name, Args: args, Position: expr.Pos()}
			} else {
				return nil, p.error("invalid function call")
			}
		} else {
			break
		}
	}

	return expr, nil
}

func (p *Parser) parsePrimaryExpr() (ExprNode, error) {
	pos := p.pos

	if p.peek() == "make" {
		return p.parseMakeExpr()
	}

	if p.peek() == "[" {
		return p.parseSliceLiteral()
	}

	if p.peek() == "(" {
		p.next()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return expr, nil
	}

	if p.peek() == "<-" {
		p.next()
		if !p.isIdent() {
			return nil, p.error("expected channel identifier after '<-'")
		}
		ch, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		return &ChanRecvNode{Chan: ch, Position: pos}, nil
	}

	if p.isLiteral() {
		return p.parseLiteral()
	}

	if p.isIdent() {
		return p.parseIdent()
	}

	return nil, p.error(fmt.Sprintf("unexpected token: '%s'", p.peek()))
}

func (p *Parser) parseMakeExpr() (ExprNode, error) {
	pos := p.pos

	if err := p.expect("make"); err != nil {
		return nil, err
	}

	if err := p.expect("("); err != nil {
		return nil, err
	}

	if p.peek() == "chan" {
		p.next()
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}

		var size ExprNode
		if p.consume(",") {
			size, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
		}

		if err := p.expect(")"); err != nil {
			return nil, err
		}

		return &ChanExprNode{Type: typ, Size: size, Position: pos}, nil
	}

	return nil, p.error("expected 'chan' after 'make('")
}

func (p *Parser) parseSliceLiteral() (ExprNode, error) {
	pos := p.pos

	if err := p.expect("["); err != nil {
		return nil, err
	}

	if err := p.expect("]"); err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	if err := p.expect("{"); err != nil {
		return nil, err
	}

	elems, err := p.parseElemList()
	if err != nil {
		return nil, err
	}

	if err := p.expect("}"); err != nil {
		return nil, err
	}

	return &SliceLiteralNode{Type: typ, Elems: elems, Position: pos}, nil
}

func (p *Parser) parseElemList() ([]ExprNode, error) {
	if p.peek() == "}" {
		return nil, nil
	}
	return p.parseExprList()
}

func (p *Parser) parseExprList() ([]ExprNode, error) {
	var exprs []ExprNode

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	exprs = append(exprs, expr)

	for p.consume(",") {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)
	}

	return exprs, nil
}

func (p *Parser) parseArgs() ([]ExprNode, error) {
	if p.peek() == ")" {
		return nil, nil
	}
	return p.parseArgList()
}

func (p *Parser) parseArgList() ([]ExprNode, error) {
	var args []ExprNode

	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	args = append(args, arg)

	for p.consume(",") {
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}

	return args, nil
}

func (p *Parser) parseLiteral() (ExprNode, error) {
	pos := p.pos
	tok := p.current

	if tok == "true" || tok == "false" {
		p.next()
		return &BasicLitNode{Kind: BOOL, Value: tok, Position: pos}, nil
	}

	if len(tok) > 0 && tok[0] == '"' {
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}
		return &BasicLitNode{Kind: STRING, Value: s, Position: pos}, nil
	}

	if len(tok) > 0 && unicode.IsDigit(rune(tok[0])) {
		p.next()
		if strings.Contains(tok, ".") {
			return &BasicLitNode{Kind: FLOAT, Value: tok, Position: pos}, nil
		}
		return &BasicLitNode{Kind: INT, Value: tok, Position: pos}, nil
	}

	return nil, p.error("not a literal")
}

func (p *Parser) parseIdent() (*IdentNode, error) {
	pos := p.pos
	if !p.isIdent() {
		return nil, p.error(fmt.Sprintf("expected identifier, got '%s'", p.peek()))
	}
	name := p.current
	p.next()
	return &IdentNode{Name: name, Position: pos}, nil
}

func (p *Parser) parseString() (string, error) {
	s := p.current
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", p.error("expected string literal")
	}
	p.next()
	return s[1 : len(s)-1], nil
}

func (p *Parser) isIdent() bool {
	if p.current == "" {
		return false
	}
	c := rune(p.current[0])
	return unicode.IsLetter(c) || c == '_'
}

func (p *Parser) isIdentAt(idx int) bool {
	if idx >= len(p.tokens) {
		return false
	}
	token := p.tokens[idx].Text
	if token == "" {
		return false
	}
	c := rune(token[0])
	return unicode.IsLetter(c) || c == '_'
}

func (p *Parser) isLiteral() bool {
	tok := p.current
	return tok == "true" || tok == "false" ||
		(len(tok) > 0 && tok[0] == '"') ||
		(len(tok) > 0 && unicode.IsDigit(rune(tok[0])))
}

func (p *Parser) isBinaryOp(op string) bool {
	return op == "+" || op == "-" || op == "*" || op == "/" ||
		op == "==" || op == "!=" || op == "<" || op == ">" ||
		op == "&&" || op == "||"
}

func (p *Parser) precedence(op string) int {
	switch op {
	case "||":
		return 1
	case "&&":
		return 2
	case "==", "!=", "<", ">":
		return 3
	case "+", "-":
		return 4
	case "*", "/":
		return 5
	default:
		return 0
	}
}

func (p *Parser) peekAhead(n int) string {
	idx := p.tokenIdx + n - 1
	if idx >= len(p.tokens) {
		return ""
	}
	return p.tokens[idx].Text
}
