package dupher

import (
	"fmt"

	"github.com/RainingComputers/deepslate/pkg/transpilers"
)

type Parser struct {
	tokens []Token
	token  Token
	source string
	pos    int
}

func Parse(tokens []Token, source string) (*ProgramNode, error) {
	return newParser(tokens, source).parse()
}

func newParser(tokens []Token, source string) *Parser {
	p := &Parser{
		source: source,
		tokens: tokens,
	}
	p.next()

	return p
}

func (p *Parser) next() {
	if p.pos < len(p.tokens) {
		p.token = p.tokens[p.pos]
		p.pos++
	}
}

func (p *Parser) peek() TokenKind {
	return p.token.Kind
}

func (p *Parser) peekAhead(n int) TokenKind {
	idx := p.pos + n - 1
	if idx >= len(p.tokens) {
		return EOF
	}

	return p.tokens[idx].Kind
}

func (p *Parser) consume(kind TokenKind) bool {
	if p.token.Kind == kind {
		p.next()
		return true
	}

	return false
}

func (p *Parser) expect(kind TokenKind) error {
	if !p.consume(kind) {
		expected := tokenKindString(kind)
		got := p.token.Text
		return p.error(fmt.Sprintf("expected '%s' got '%s'", expected, got))
	}

	return nil
}

func (p *Parser) error(msg string) error {
	return &transpilers.ParseError{
		Message: msg,
		Line:    p.token.Line,
		Column:  p.token.Col,
		Source:  p.source,
	}
}

func (p *Parser) loc() (int, int, int) {
	return p.pos, p.token.Line, p.token.Col
}

func (p *Parser) parse() (*ProgramNode, error) {
	return p.parseProgram()
}

func (p *Parser) parseProgram() (*ProgramNode, error) {
	pos, line, col := p.loc()

	packageDecl, err := p.parsePackageDecl()
	if err != nil {
		return nil, err
	}

	imports, err := p.parseImports()
	if err != nil {
		return nil, err
	}

	decls, err := p.parseDecls()
	if err != nil {
		return nil, err
	}

	return &ProgramNode{
		PackageDecl: &packageDecl,
		Imports:     imports,
		Decls:       decls,
		Position:    pos,
		Line:        line,
		Col:         col,
	}, nil
}

func (p *Parser) parsePackageDecl() (PackageDeclNode, error) {
	err := p.expect(PACKAGE)
	if err != nil {
		return PackageDeclNode{}, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return PackageDeclNode{}, err
	}

	return PackageDeclNode{
		Name:     name.Name,
		Position: name.Position,
		Line:     name.Line,
		Col:      name.Col,
	}, nil
}

func (p *Parser) parseImports() ([]ImportDeclNode, error) {
	var imports []ImportDeclNode

	for p.peek() == IMPORT {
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

	err := p.expect(IMPORT)
	if err != nil {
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

func (p *Parser) parseImportSpec() ([]ImportSpecNode, error) {
	if p.peek() == DOUBLE_QUOTE {
		spec, err := p.parseImportItem()
		if err != nil {
			return nil, err
		}

		return []ImportSpecNode{spec}, nil
	}

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	specs, err := p.parseImportList()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return specs, nil
}

func (p *Parser) parseImportList() ([]ImportSpecNode, error) {
	var specs []ImportSpecNode

	for p.peek() != CLOSE_PAREN && p.peek() != EOF {
		spec, err := p.parseImportItem()
		if err != nil {
			return nil, err
		}

		specs = append(specs, spec)
	}

	return specs, nil
}

func (p *Parser) parseImportItem() (ImportSpecNode, error) {
	line, col := p.token.Line, p.token.Col

	path, err := p.parseString()
	if err != nil {
		return ImportSpecNode{}, err
	}

	return ImportSpecNode{
		Path:     path,
		Position: 0,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseDecls() ([]DeclNode, error) {
	var decls []DeclNode

	for p.peek() != EOF {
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
	case FUNC:
		return p.parseFuncDecl()
	default:
		msg := fmt.Sprintf("expected func declaration got '%s'", p.token.Text)
		return nil, p.error(msg)
	}
}

func (p *Parser) parseType() (TypeNode, error) {
	switch p.peek() {
	case CHAN:
		return p.parseChanType()
	case MAP:
		return p.parseMapType()
	case OPEN_SQUARE:
		return p.parseSliceType()
	case OPEN_PAREN:
		return p.parseTupleType()
	case IDENT:
		return p.parseIdentType()
	default:
		return nil, p.error(fmt.Sprintf("expected type got '%s'", p.token.Text))
	}
}

func (p *Parser) parseTupleType() (TypeNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	types, err := p.parseTypeList()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &TupleTypeNode{
		Types:    types,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseTypeList() ([]TypeNode, error) {
	var types []TypeNode

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	types = append(types, typ)

	for p.consume(COMMA) {
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}

		types = append(types, typ)
	}

	return types, nil
}

func (p *Parser) parseChanType() (TypeNode, error) {
	pos, line, col := p.loc()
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
}

func (p *Parser) parseMapType() (TypeNode, error) {
	pos, line, col := p.loc()
	p.next()

	err := p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	key, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	value, err := p.parseType()
	if err != nil {
		return nil, err
	}

	return &MapTypeNode{
		Key:      key,
		Value:    value,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseSliceType() (TypeNode, error) {
	pos, line, col := p.loc()
	p.next()

	err := p.expect(CLOSE_SQUARE)
	if err != nil {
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
}

func (p *Parser) parseIdentType() (TypeNode, error) {
	pos, line, col := p.loc()
	name := p.token.Text
	p.next()

	if p.peek() == DOT && p.peekAhead(1) == IDENT {
		name += "."
		p.next()
		name += p.token.Text
		p.next()

		if name == "sync.Mutex" || name == "sync.WaitGroup" || name == "time.Duration" {
			return &BasicTypeNode{
				Name:     name,
				Position: pos,
				Line:     line,
				Col:      col,
			}, nil
		}
	}

	isBasicType := name == "int" || name == "bool" || name == "string" ||
		name == "float" || name == "float64" || name == "byte" || name == "error"

	if isBasicType {
		return &BasicTypeNode{
			Name:     name,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return &UserTypeNode{
		Name:     name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseFuncDecl() (*FuncDeclNode, error) {
	pos, line, col := p.loc()

	err := p.expect(FUNC)
	if err != nil {
		return nil, err
	}

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	var result TypeNode
	if p.peek() != OPEN_CURLY {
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
		Body:     body,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseParams() ([]ParamNode, error) {
	if p.peek() == CLOSE_PAREN {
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

	for p.consume(COMMA) {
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

func (p *Parser) parseBlock() (BlockNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_CURLY)
	if err != nil {
		return BlockNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return BlockNode{}, err
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
		return BlockNode{}, err
	}

	return BlockNode{Stmts: stmts, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseStmts() ([]StmtNode, error) {
	var stmts []StmtNode

	for p.peek() != CLOSE_CURLY && p.peek() != EOF &&
		p.peek() != CASE && p.peek() != DEFAULT {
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
	case VAR:
		return p.parseVarDecl()
	case GO:
		return p.parseGoStmt()
	case IF:
		return p.parseIfStmt()
	case FOR:
		return p.parseForStmt()
	case SWITCH:
		return p.parseSwitchStmt()
	case SELECT:
		return p.parseSelectStmt()
	case RETURN:
		return p.parseReturnStmt()
	default:
		if p.peek() == IDENT {
			namePos, nameLine, nameCol := p.loc()
			name := p.token.Text

			switch p.peekAhead(1) {
			case COMMA:
				names, err := p.parseIdentList()
				if err != nil {
					return nil, err
				}

				if p.peek() == EQUAL {
					return p.parseAssignTupleStmt(names, namePos, nameLine, nameCol)
				} else if p.peek() == WALRUS {
					return p.parseShortVarTupleDecl(names, namePos, nameLine, nameCol)
				}

				return nil, p.error("expected = or := after identifier list")
			case EQUAL:
				return p.parseAssignStmt(name, namePos, nameLine, nameCol)
			case WALRUS:
				return p.parseShortVarDecl(name, namePos, nameLine, nameCol)
			case RECV:
				return p.parseSendStmt(name, namePos, nameLine, nameCol)
			case DOT:
				if p.peekAhead(2) == ADD {
					return p.parseAddTaskGroupStmt(name, namePos, nameLine, nameCol)
				}
				if p.peekAhead(2) == DONE {
					return p.parseDoneTaskGroupStmt(name, namePos, nameLine, nameCol)
				}
				if p.peekAhead(2) == LOCK {
					return p.parseLockStmt(name, namePos, nameLine, nameCol)
				}
				if p.peekAhead(2) == UNLOCK {
					return p.parseUnlockStmt(name, namePos, nameLine, nameCol)
				}
				if p.peekAhead(2) == WAIT {
					return p.parseWaitTaskGroupStmt(name, namePos, nameLine, nameCol)
				}
			}
		}

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		return &ExprStmtNode{X: expr, Position: pos, Line: line, Col: col}, nil
	}
}

func (p *Parser) parseAssignStmt(name string, pos, line, col int) (StmtNode, error) {
	p.next()
	p.next()

	rhs, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &AssignStmtNode{
		Lhs:      name,
		Rhs:      rhs,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseShortVarDecl(name string, pos, line, col int) (StmtNode, error) {
	p.next()
	p.next()

	rhs, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ShortVarDeclNode{
		Name:     name,
		Init:     rhs,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseSendStmt(name string, pos, line, col int) (StmtNode, error) {
	p.next()
	p.next()

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &SendStmtNode{
		Chan:     name,
		Value:    value,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseAddTaskGroupStmt(
	name string,
	pos, line, col int,
) (StmtNode, error) {
	p.next()
	p.next()
	p.next()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	task, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &AddTaskGroupStmtNode{
		Group:    name,
		Task:     task,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseDoneTaskGroupStmt(
	name string,
	pos, line, col int,
) (StmtNode, error) {
	p.next()
	p.next()
	p.next()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &DoneTaskGroupStmtNode{
		Group:    name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseLockStmt(
	name string,
	pos, line, col int,
) (StmtNode, error) {
	p.next()
	p.next()
	p.next()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &LockStmtNode{
		Ident:    name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseUnlockStmt(
	name string,
	pos, line, col int,
) (StmtNode, error) {
	p.next()
	p.next()
	p.next()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &UnlockStmtNode{
		Ident:    name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseWaitTaskGroupStmt(
	name string,
	pos, line, col int,
) (StmtNode, error) {
	p.next()
	p.next()
	p.next()

	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &WaitTaskGroupStmtNode{
		Group:    name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseIdentList() ([]string, error) {
	var names []string

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	names = append(names, name.Name)

	for p.consume(COMMA) {
		name, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		names = append(names, name.Name)
	}

	return names, nil
}

func (p *Parser) parseAssignTupleStmt(
	names []string,
	pos, line, col int,
) (StmtNode, error) {
	err := p.expect(EQUAL)
	if err != nil {
		return nil, err
	}

	rhs, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &AssignTupleStmtNode{
		Lhs:      names,
		Rhs:      rhs,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseShortVarTupleDecl(
	names []string,
	pos, line, col int,
) (StmtNode, error) {
	err := p.expect(WALRUS)
	if err != nil {
		return nil, err
	}

	rhs, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ShortVarTupleDeclNode{
		Names:    names,
		Init:     rhs,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseVarDecl() (*VarDeclNode, error) {
	pos, line, col := p.loc()

	err := p.expect(VAR)
	if err != nil {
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
	if p.consume(EQUAL) {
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

	err := p.expect(GO)
	if err != nil {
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

	err := p.expect(IF)
	if err != nil {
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
	if p.consume(ELSE) {
		if p.peek() == IF {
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
			elseBlock, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			els = &elseBlock
		}
	}

	return &IfStmtNode{
		Cond:     cond,
		Then:     then,
		Else:     els,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseForStmt() (*ForStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(FOR)
	if err != nil {
		return nil, err
	}

	if p.peek() == OPEN_CURLY {
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		return &ForStmtNode{Body: body, Position: pos, Line: line, Col: col}, nil
	}

	isRangeLoop := p.peek() == IDENT &&
		(p.peekAhead(1) == WALRUS ||
			(p.peekAhead(1) == COMMA && p.peekAhead(3) == WALRUS))

	if isRangeLoop {
		rangeClause, err := p.parseRangeClause()
		if err != nil {
			return nil, err
		}

		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		return &ForStmtNode{
			Range:    &rangeClause,
			Body:     body,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ForStmtNode{Cond: cond, Body: body, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseSwitchStmt() (*SwitchStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(SWITCH)
	if err != nil {
		return nil, err
	}

	tag, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_CURLY)
	if err != nil {
		return nil, err
	}

	cases, err := p.parseCases()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
		return nil, err
	}

	return &SwitchStmtNode{
		Tag:      tag,
		Cases:    cases,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseSelectStmt() (*SelectStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(SELECT)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_CURLY)
	if err != nil {
		return nil, err
	}

	cases, err := p.parseSelectCases()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
		return nil, err
	}

	return &SelectStmtNode{Cases: cases, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseReturnStmt() (StmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(RETURN)
	if err != nil {
		return nil, err
	}

	if p.peek() == CLOSE_CURLY || p.peek() == EOF {
		return &ReturnStmtNode{Position: pos, Line: line, Col: col}, nil
	}

	result, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if p.peek() == COMMA {
		p.next()
		results := []ExprNode{result}

		for {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			results = append(results, expr)

			if !p.consume(COMMA) {
				break
			}
		}

		return &ReturnTupleStmtNode{
			Results:  results,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return &ReturnStmtNode{Result: result, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseRangeClause() (RangeClauseNode, error) {
	pos, line, col := p.loc()

	key, err := p.parseIdent()
	if err != nil {
		return RangeClauseNode{}, err
	}

	var value *string
	if p.consume(COMMA) {
		valueIdent, err := p.parseIdent()
		if err != nil {
			return RangeClauseNode{}, err
		}

		value = &valueIdent.Name
	}

	err = p.expect(WALRUS)
	if err != nil {
		return RangeClauseNode{}, err
	}

	err = p.expect(RANGE)
	if err != nil {
		return RangeClauseNode{}, err
	}

	x, err := p.parseExpr()
	if err != nil {
		return RangeClauseNode{}, err
	}

	return RangeClauseNode{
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

	for p.peek() == CASE || p.peek() == DEFAULT {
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

	if p.consume(DEFAULT) {
		err := p.expect(COLON)
		if err != nil {
			return CaseClauseNode{}, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return CaseClauseNode{}, err
		}

		return CaseClauseNode{
			Default:  true,
			Body:     stmts,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	err := p.expect(CASE)
	if err != nil {
		return CaseClauseNode{}, err
	}

	x, err := p.parseExpr()
	if err != nil {
		return CaseClauseNode{}, err
	}

	err = p.expect(COLON)
	if err != nil {
		return CaseClauseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return CaseClauseNode{}, err
	}

	return CaseClauseNode{X: x, Body: stmts, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseSelectCases() ([]SelectCaseNode, error) {
	var cases []SelectCaseNode

	for p.peek() == CASE || p.peek() == DEFAULT {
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

	if p.consume(DEFAULT) {
		err := p.expect(COLON)
		if err != nil {
			return SelectCaseNode{}, err
		}

		stmts, err := p.parseStmts()
		if err != nil {
			return SelectCaseNode{}, err
		}

		return SelectCaseNode{
			Default:  true,
			Body:     stmts,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	err := p.expect(CASE)
	if err != nil {
		return SelectCaseNode{}, err
	}

	chanOp, err := p.parseChannelOp()
	if err != nil {
		return SelectCaseNode{}, err
	}

	err = p.expect(COLON)
	if err != nil {
		return SelectCaseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return SelectCaseNode{}, err
	}

	return SelectCaseNode{
		Op:       chanOp,
		Body:     stmts,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseChannelOp() (ChanOpNode, error) {
	if p.peek() == IDENT && p.peekAhead(1) == WALRUS && p.peekAhead(2) == RECV {
		name := p.token.Text
		namePos, nameLine, nameCol := p.loc()
		p.next()
		p.next()
		p.next()

		if p.peek() != IDENT {
			return nil, p.error("expected channel identifier after <-")
		}

		chanName := p.token.Text
		p.next()

		return &ChanRecvAssignOpNode{
			Name:     name,
			Chan:     chanName,
			Position: namePos,
			Line:     nameLine,
			Col:      nameCol,
		}, nil
	}

	if p.peek() == IDENT && p.peekAhead(1) == RECV {
		name := p.token.Text
		namePos, nameLine, nameCol := p.loc()
		p.next()
		p.next()

		value, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		return &ChanSendOpNode{
			Chan:     name,
			Value:    value,
			Position: namePos,
			Line:     nameLine,
			Col:      nameCol,
		}, nil
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if chanRecv, ok := expr.(*ChanRecvNode); ok {
		return &ChanRecvOpNode{
			Chan:     chanRecv.Chan,
			Position: chanRecv.Position,
			Line:     chanRecv.Line,
			Col:      chanRecv.Col,
		}, nil
	}

	return nil, p.error("expected channel operation in select case")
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
		opKind := p.peek()
		if !p.isBinaryOp(opKind) {
			break
		}

		opPrec := p.precedence(opKind)
		if opPrec < prec {
			break
		}

		opText := p.token.Text
		p.next()
		right, err := p.parseBinaryExpr(opPrec + 1)
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       opText,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseUnaryExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case BANG:
		p.next()
		x, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}

		return &UnaryExprNode{Op: "!", X: x, Position: pos, Line: line, Col: col}, nil

	case MINUS:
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

	switch p.peek() {
	case MAKE:
		return p.parseMakeExpr()

	case MAP:
		return p.parseMapLiteral()

	case OPEN_SQUARE:
		return p.parseSliceLiteral()

	case OPEN_PAREN:
		p.next()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_PAREN)
		if err != nil {
			return nil, err
		}

		return expr, nil

	case RECV:
		p.next()
		if p.peek() != IDENT {
			return nil, p.error("expected channel identifier after <-")
		}

		chanName := p.token.Text
		p.next()

		return &ChanRecvNode{Chan: chanName, Position: pos, Line: line, Col: col}, nil

	case TRUE, FALSE, INT, FLOAT, DOUBLE_QUOTE:
		return p.parseLiteral()

	case IDENT:
		ident, err := p.parseIdent()
		if err != nil {
			return nil, err
		}

		if ident.Name == "time" && p.peek() == DOT {
			return p.parseDurationLiteral(ident.Position, ident.Line, ident.Col)
		}

		if p.peek() == DOT {
			return p.parsePkgQualifiedCallExpr(ident)
		}

		if p.peek() == OPEN_PAREN {
			return p.parseCallExpr(
				"",
				ident.Name,
				nil,
				ident.Position,
				ident.Line,
				ident.Col,
			)
		}

		return ident, nil

	default:
		return nil, p.error(fmt.Sprintf("unexpected token '%s'", p.token.Text))
	}
}

func (p *Parser) parseDurationLiteral(pos, line, col int) (ExprNode, error) {
	p.next()

	if p.peek() != IDENT {
		return nil, p.error("expected duration unit after time.")
	}

	unit := p.token.Text
	if unit != "Second" && unit != "Millisecond" && unit != "Minute" && unit != "Hour" {
		return nil, p.error(fmt.Sprintf("unknown duration unit: time.%s", unit))
	}

	p.next()

	return &BasicLitNode{
		Kind:     LIT_DURATION,
		Value:    "time." + unit,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parsePkgQualifiedCallExpr(
	pkg *IdentNode,
) (ExprNode, error) {
	p.next()

	fun, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	var typeParam TypeNode

	if p.peek() == OPEN_SQUARE {
		typeParam, err = p.parseTypeParamExpr()
		if err != nil {
			return nil, err
		}
	}

	return p.parseCallExpr(
		pkg.Name, fun.Name, typeParam,
		pkg.Position, pkg.Line, pkg.Col,
	)
}

func (p *Parser) parseCallExpr(
	pkg string, name string, typeParam TypeNode,
	pos, line, col int,
) (ExprNode, error) {
	err := p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	args, err := p.parseArgs()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &CallExprNode{
		Package:   pkg,
		Fun:       name,
		Args:      args,
		TypeParam: typeParam,
		Position:  pos,
		Line:      line,
		Col:       col,
	}, nil
}

func (p *Parser) parseTypeParamExpr() (TypeNode, error) {
	p.next()

	typeParam, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	return typeParam, nil
}

func (p *Parser) parseMakeExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(MAKE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	if p.peek() == CHAN {
		p.next()
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}

		var size ExprNode
		if p.consume(COMMA) {
			size, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
		}

		err = p.expect(CLOSE_PAREN)
		if err != nil {
			return nil, err
		}

		return &ChanExprNode{
			Type:     typ,
			Size:     size,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return nil, p.error("expected 'chan' after 'make('")
}

func (p *Parser) parseSliceLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_CURLY)
	if err != nil {
		return nil, err
	}

	elems, err := p.parseElemList()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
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

func (p *Parser) parseMapLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	p.next()

	err := p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	keyType, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	valueType, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_CURLY)
	if err != nil {
		return nil, err
	}

	keys, values, err := p.parseKVList()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
		return nil, err
	}

	return &MapLiteralNode{
		KeyType:   keyType,
		ValueType: valueType,
		Keys:      keys,
		Values:    values,
		Position:  pos,
		Line:      line,
		Col:       col,
	}, nil
}

func (p *Parser) parseKVList() ([]ExprNode, []ExprNode, error) {
	if p.peek() == CLOSE_CURLY {
		return nil, nil, nil
	}

	var keys []ExprNode
	var values []ExprNode

	key, err := p.parseExpr()
	if err != nil {
		return nil, nil, err
	}

	err = p.expect(COLON)
	if err != nil {
		return nil, nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, nil, err
	}

	keys = append(keys, key)
	values = append(values, value)

	for p.consume(COMMA) {
		if p.peek() == CLOSE_CURLY {
			break
		}

		key, err := p.parseExpr()
		if err != nil {
			return nil, nil, err
		}

		err = p.expect(COLON)
		if err != nil {
			return nil, nil, err
		}

		value, err := p.parseExpr()
		if err != nil {
			return nil, nil, err
		}

		keys = append(keys, key)
		values = append(values, value)
	}

	return keys, values, nil
}

func (p *Parser) parseElemList() ([]ExprNode, error) {
	if p.peek() == CLOSE_CURLY {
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

	for p.consume(COMMA) {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		exprs = append(exprs, expr)
	}

	return exprs, nil
}

func (p *Parser) parseArgs() ([]ExprNode, error) {
	if p.peek() == CLOSE_PAREN {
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

	for p.consume(COMMA) {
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

	switch p.peek() {
	case TRUE, FALSE:
		tok := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_BOOL,
			Value:    tok,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case DOUBLE_QUOTE:
		s, err := p.parseString()
		if err != nil {
			return nil, err
		}
		return &BasicLitNode{
			Kind:     LIT_STRING,
			Value:    s,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case INT:
		tok := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_INT,
			Value:    tok,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case FLOAT:
		tok := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_FLOAT,
			Value:    tok,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	default:
		return nil, p.error("expected a valid literal")
	}
}

func (p *Parser) parseIdent() (*IdentNode, error) {
	pos, line, col := p.loc()
	if p.peek() != IDENT {
		return nil, p.error(fmt.Sprintf("expected identifier got '%s'", p.token.Text))
	}

	name := p.token.Text
	p.next()

	return &IdentNode{Name: name, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseString() (string, error) {
	err := p.expect(DOUBLE_QUOTE)
	if err != nil {
		return "", err
	}

	if p.peek() != STRING {
		return "", p.error("expected string content after opening quote")
	}

	s := p.token.Text
	p.next()

	err = p.expect(DOUBLE_QUOTE)
	if err != nil {
		return "", err
	}

	return s, nil
}

func (p *Parser) isBinaryOp(op TokenKind) bool {
	return op == PLUS || op == MINUS || op == ASTERISK || op == FORWARD_SLASH ||
		op == PERCENT ||
		op == DOUBLE_EQUAL ||
		op == NOT_EQUAL ||
		op == LESS_THAN ||
		op == GREATER_THAN ||
		op == DOUBLE_AMPERSAND ||
		op == DOUBLE_PIPE
}

func (p *Parser) precedence(op TokenKind) int {
	switch op {
	case DOUBLE_PIPE:
		return 1
	case DOUBLE_AMPERSAND:
		return 2
	case DOUBLE_EQUAL, NOT_EQUAL, LESS_THAN, GREATER_THAN:
		return 3
	case PLUS, MINUS:
		return 4
	case ASTERISK, FORWARD_SLASH, PERCENT:
		return 5
	default:
		return 0
	}
}
