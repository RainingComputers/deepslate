package dupher

import (
	"fmt"
	"strings"
	"unicode"
)

type Token struct {
	Text string
	Line int
	Col  int
}

type Parser struct {
	tokens []Token
	token  Token
	source string
	pos    int
}

func NewParser(source string) *Parser {
	p := &Parser{
		source: source,
		tokens: Tokenize(source),
		token:  Token{Line: 1, Col: 1},
	}
	p.next()

	return p
}

func (p *Parser) next() {
	if p.pos < len(p.tokens) {
		p.token = p.tokens[p.pos]
		p.pos++
	} else {
		p.token = Token{Text: "", Line: p.token.Line, Col: p.token.Col}
	}
}

func (p *Parser) peek() string {
	return p.token.Text
}

func (p *Parser) consume(s string) bool {
	if p.token.Text == s {
		p.next()
		return true
	}

	return false
}

func (p *Parser) expect(s string) error {
	if !p.consume(s) {
		return p.error(fmt.Sprintf("expected '%s', got '%s'", s, p.token.Text))
	}

	return nil
}

func (p *Parser) error(msg string) error {
	return &ParseError{
		Message: msg,
		Line:    p.token.Line,
		Column:  p.token.Col,
		Source:  p.source,
	}
}

func (p *Parser) loc() (int, int, int) {
	return p.pos, p.token.Line, p.token.Col
}

func (p *Parser) Parse() (*ProgramNode, error) {
	return p.parseProgram()
}

func (p *Parser) parseProgram() (*ProgramNode, error) {
	pos, line, col := p.loc()
	prog := &ProgramNode{
		Position: pos,
		Line:     line,
		Col:      col,
	}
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

	return &PackageDeclNode{
		Name:     name.Name,
		Position: name.Position,
		Line:     name.Line,
		Col:      name.Col,
	}, nil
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
	pos, line, col := p.loc()

	if err := p.expect("import"); err != nil {
		return ImportDeclNode{}, err
	}

	specs, err := p.parseImportSpec()
	if err != nil {
		return ImportDeclNode{}, err
	}

	return ImportDeclNode{
		Specs:    specs,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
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
	case "func":
		return p.parseFuncDecl()
	default:
		return nil, p.error(fmt.Sprintf("expected func declaration, got '%s'", p.peek()))
	}
}

func (p *Parser) parseType() (TypeNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case "int", "bool", "string", "float64":
		name := p.token.Text
		p.next()

		return &BasicTypeNode{
			Name:     name,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case "chan":
		p.next()
		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}

		return &ChanTypeNode{
			Elem:     elem,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case "[":
		p.next()
		if err := p.expect("]"); err != nil {
			return nil, err
		}

		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}

		return &SliceTypeNode{
			Elem:     elem,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	default:
		if p.isIdent() {
			name := p.token.Text
			p.next()

			if p.peek() == "." && p.isIdentAt(p.pos) {
				name += "."
				p.next()
				name += p.token.Text
				p.next()

				if name == "sync.Mutex" || name == "sync.WaitGroup" {
					return &BasicTypeNode{
						Name:     name,
						Position: pos,
						Line:     line,
						Col:      col,
					}, nil
				}
			}

			return &UserTypeNode{
				Name:     name,
				Position: pos,
				Line:     line,
				Col:      col,
			}, nil
		}

		return nil, p.error(fmt.Sprintf("expected type, got '%s'", p.peek()))
	}
}

func (p *Parser) parseFuncDecl() (*FuncDeclNode, error) {
	pos, line, col := p.loc()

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

	return &FuncDeclNode{
		Name:     name.Name,
		Params:   params,
		Result:   result,
		Body:     *body,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseParams() ([]ParamNode, error) {
	if p.peek() == ")" {
		return nil, nil
	}

	return p.parseParamList()
}

func (p *Parser) parseParamList() ([]ParamNode, error) {
	var params []ParamNode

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

func (p *Parser) parseParam() (ParamNode, error) {
	pos, line, col := p.loc()

	name, err := p.parseIdent()
	if err != nil {
		return ParamNode{}, err
	}

	typ, err := p.parseType()
	if err != nil {
		return ParamNode{}, err
	}

	return ParamNode{
		Name:     name.Name,
		Type:     typ,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseBlock() (*BlockNode, error) {
	pos, line, col := p.loc()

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

	return &BlockNode{Stmts: stmts, Position: pos, Line: line, Col: col}, nil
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
	pos, line, col := p.loc()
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
		if p.isIdent() && p.peekAhead(1) == "=" {
			name := p.token.Text
			namePos, nameLine, nameCol := p.loc()
			p.next()
			p.next()

			rhs, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			return &AssignStmtNode{Lhs: name, Rhs: rhs, Position: namePos, Line: nameLine, Col: nameCol}, nil
		}

		if p.isIdent() && p.peekAhead(1) == ":=" {
			name := p.token.Text
			namePos, nameLine, nameCol := p.loc()
			p.next()
			p.next()

			rhs, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			return &ShortVarDeclNode{Name: name, Init: rhs, Position: namePos, Line: nameLine, Col: nameCol}, nil
		}

		if p.isIdent() && p.peekAhead(1) == "<-" {
			name := p.token.Text
			namePos, nameLine, nameCol := p.loc()
			p.next()
			p.next()

			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			return &SendStmtNode{Chan: name, Value: value, Position: namePos, Line: nameLine, Col: nameCol}, nil
		}

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		return &ExprStmtNode{X: expr, Position: pos, Line: line, Col: col}, nil
	}
}

func (p *Parser) parseVarDecl() (*VarDeclNode, error) {
	pos, line, col := p.loc()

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

	return &VarDeclNode{
		Name:     name.Name,
		Type:     typ,
		Init:     init,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseGoStmt() (*GoStmtNode, error) {
	pos, line, col := p.loc()

	if err := p.expect("go"); err != nil {
		return nil, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	call, ok := expr.(*CallExprNode)
	if !ok {
		return nil, p.error("go statement requires a function call")
	}

	return &GoStmtNode{Call: *call, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseIfStmt() (*IfStmtNode, error) {
	pos, line, col := p.loc()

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
		if p.peek() == "if" {
			elseIfStmt, err := p.parseIfStmt()
			if err != nil {
				return nil, err
			}

			els = &BlockNode{
				Stmts:    []StmtNode{elseIfStmt},
				Position: elseIfStmt.Position,
				Line:     elseIfStmt.Line,
				Col:      elseIfStmt.Col,
			}
		} else {
			els, err = p.parseBlock()
			if err != nil {
				return nil, err
			}
		}
	}

	return &IfStmtNode{
		Cond:     cond,
		Then:     *then,
		Else:     els,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseForStmt() (*ForStmtNode, error) {
	pos, line, col := p.loc()

	if err := p.expect("for"); err != nil {
		return nil, err
	}

	if p.peek() == "{" {
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		return &ForStmtNode{Body: *body, Position: pos, Line: line, Col: col}, nil
	}

	if p.isIdent() && (p.peekAhead(1) == ":=" || (p.peekAhead(1) == "," && p.peekAhead(3) == ":=")) {
		rangeClause, err := p.parseRangeClause()
		if err != nil {
			return nil, err
		}

		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		return &ForStmtNode{Range: rangeClause, Body: *body, Position: pos, Line: line, Col: col}, nil
	}

	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ForStmtNode{Cond: cond, Body: *body, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseSwitchStmt() (*SwitchStmtNode, error) {
	pos, line, col := p.loc()

	if err := p.expect("switch"); err != nil {
		return nil, err
	}

	tag, err := p.parseExpr()
	if err != nil {
		return nil, err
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

	return &SwitchStmtNode{Tag: tag, Cases: cases, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseSelectStmt() (*SelectStmtNode, error) {
	pos, line, col := p.loc()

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

	return &SelectStmtNode{Cases: cases, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseReturnStmt() (*ReturnStmtNode, error) {
	pos, line, col := p.loc()

	if err := p.expect("return"); err != nil {
		return nil, err
	}

	if p.peek() == "}" || p.peek() == "" {
		return &ReturnStmtNode{Position: pos, Line: line, Col: col}, nil
	}

	result, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ReturnStmtNode{Result: result, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseRangeClause() (*RangeClauseNode, error) {
	pos, line, col := p.loc()

	key, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	var value *string
	if p.consume(",") {
		valueIdent, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		value = &valueIdent.Name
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

	return &RangeClauseNode{
		Key:      key.Name,
		Value:    value,
		X:        x,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseCases() ([]CaseClauseNode, error) {
	var cases []CaseClauseNode

	for p.peek() == "case" || p.peek() == "default" {
		c, err := p.parseCase()
		if err != nil {
			return nil, err
		}

		cases = append(cases, c)
	}

	return cases, nil
}

func (p *Parser) parseCase() (CaseClauseNode, error) {
	pos, line, col := p.loc()

	if p.consume("default") {
		if err := p.expect(":"); err != nil {
			return CaseClauseNode{}, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return CaseClauseNode{}, err
		}

		return CaseClauseNode{Default: true, Body: stmts, Position: pos, Line: line, Col: col}, nil
	}

	if err := p.expect("case"); err != nil {
		return CaseClauseNode{}, err
	}

	list, err := p.parseExpr()
	if err != nil {
		return CaseClauseNode{}, err
	}

	if err := p.expect(":"); err != nil {
		return CaseClauseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return CaseClauseNode{}, err
	}

	return CaseClauseNode{List: list, Body: stmts, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseSelectCases() ([]SelectCaseNode, error) {
	var cases []SelectCaseNode

	for p.peek() == "case" || p.peek() == "default" {
		c, err := p.parseSelectCase()
		if err != nil {
			return nil, err
		}

		cases = append(cases, c)
	}

	return cases, nil
}

func (p *Parser) parseSelectCase() (SelectCaseNode, error) {
	pos, line, col := p.loc()

	if p.consume("default") {
		if err := p.expect(":"); err != nil {
			return SelectCaseNode{}, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return SelectCaseNode{}, err
		}

		return SelectCaseNode{Default: true, Body: stmts, Position: pos, Line: line, Col: col}, nil
	}

	if err := p.expect("case"); err != nil {
		return SelectCaseNode{}, err
	}

	var chanOp ChanOpNode
	var err error

	if p.isIdent() && p.peekAhead(1) == ":=" && p.peekAhead(2) == "<-" {
		name := p.token.Text
		namePos, nameLine, nameCol := p.loc()
		p.next()
		p.next()
		p.next()

		if !p.isIdent() {
			return SelectCaseNode{}, p.error("expected channel identifier after <-")
		}

		chanName := p.token.Text
		p.next()

		chanOp = &ChanRecvAssignOpNode{Name: name, Chan: chanName, Position: namePos, Line: nameLine, Col: nameCol}
	} else if p.isIdent() && p.peekAhead(1) == "<-" {
		name := p.token.Text
		namePos, nameLine, nameCol := p.loc()
		p.next()
		p.next()

		value, err := p.parseExpr()
		if err != nil {
			return SelectCaseNode{}, err
		}

		chanOp = &ChanSendOpNode{Chan: name, Value: value, Position: namePos, Line: nameLine, Col: nameCol}
	} else {
		expr, err := p.parseExpr()
		if err != nil {
			return SelectCaseNode{}, err
		}

		if chanRecv, ok := expr.(*ChanRecvNode); ok {
			chanOp = &ChanRecvOpNode{Chan: chanRecv.Chan, Position: chanRecv.Position, Line: chanRecv.Line, Col: chanRecv.Col}
		} else {
			return SelectCaseNode{}, p.error("expected channel operation in select case")
		}
	}

	if err := p.expect(":"); err != nil {
		return SelectCaseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return SelectCaseNode{}, err
	}

	return SelectCaseNode{Op: chanOp, Body: stmts, Position: pos, Line: line, Col: col}, nil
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

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{X: left, Op: op, Y: right, Position: leftPos, Line: leftLine, Col: leftCol}
	}

	return left, nil
}

func (p *Parser) parseUnaryExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case "!":
		p.next()
		x, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}

		return &UnaryExprNode{Op: "!", X: x, Position: pos, Line: line, Col: col}, nil

	case "-":
		p.next()
		x, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}

		return &UnaryExprNode{Op: "-", X: x, Position: pos, Line: line, Col: col}, nil

	default:
		return p.parsePrimaryExpr()
	}
}

func (p *Parser) parsePrimaryExpr() (ExprNode, error) {
	pos, line, col := p.loc()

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
			return nil, p.error("expected channel identifier after <-")
		}

		chanName := p.token.Text
		p.next()

		return &ChanRecvNode{Chan: chanName, Position: pos, Line: line, Col: col}, nil
	}

	if p.isLiteral() {
		return p.parseLiteral()
	}

	if p.isIdent() {
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		if p.peek() == "(" {
			p.next()
			args, err := p.parseArgs()
			if err != nil {
				return nil, err
			}

			if err := p.expect(")"); err != nil {
				return nil, err
			}

			return &CallExprNode{
				Fun:      ident.Name,
				Args:     args,
				Position: ident.Position,
				Line:     ident.Line,
				Col:      ident.Col,
			}, nil
		}

		return ident, nil
	}

	return nil, p.error(fmt.Sprintf("unexpected token: '%s'", p.peek()))
}

func (p *Parser) parseMakeExpr() (ExprNode, error) {
	pos, line, col := p.loc()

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

		return &ChanExprNode{Type: typ, Size: size, Position: pos, Line: line, Col: col}, nil
	}

	return nil, p.error("expected 'chan' after 'make('")
}

func (p *Parser) parseSliceLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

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

	return &SliceLiteralNode{
		Type:     typ,
		Elems:    elems,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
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
	pos, line, col := p.loc()
	tok := p.token.Text

	if tok == "true" || tok == "false" {
		p.next()
		return &BasicLitNode{Kind: BOOL, Value: tok, Position: pos, Line: line, Col: col}, nil
	}

	if len(tok) > 0 && tok[0] == '"' {
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}

		return &BasicLitNode{Kind: STRING, Value: s, Position: pos, Line: line, Col: col}, nil
	}

	if len(tok) > 0 && unicode.IsDigit(rune(tok[0])) {
		p.next()
		if strings.Contains(tok, ".") {
			return &BasicLitNode{Kind: FLOAT, Value: tok, Position: pos, Line: line, Col: col}, nil
		}

		return &BasicLitNode{Kind: INT, Value: tok, Position: pos, Line: line, Col: col}, nil
	}

	return nil, p.error("not a literal")
}

func (p *Parser) parseIdent() (*IdentNode, error) {
	pos, line, col := p.loc()
	if !p.isIdent() {
		return nil, p.error(fmt.Sprintf("expected identifier, got '%s'", p.peek()))
	}

	name := p.token.Text
	p.next()

	return &IdentNode{Name: name, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseString() (string, error) {
	s := p.token.Text
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return "", p.error("expected string literal")
	}
	p.next()

	return s[1 : len(s)-1], nil
}

func (p *Parser) isIdent() bool {
	if p.token.Text == "" {
		return false
	}

	c := rune(p.token.Text[0])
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
	tok := p.token.Text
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
	idx := p.pos + n - 1
	if idx >= len(p.tokens) {
		return ""
	}

	return p.tokens[idx].Text
}
