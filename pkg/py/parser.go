package py

import (
	"fmt"

	"github.com/RainingComputers/dupher/pkg"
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
	for p.pos < len(p.tokens) {
		p.token = p.tokens[p.pos]
		p.pos++
		if p.token.Kind != NEWLINE {
			break
		}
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
		if got == "" {
			got = tokenKindString(p.token.Kind)
		}
		return p.error(fmt.Sprintf("expected '%s' got '%s'", expected, got))
	}

	return nil
}

func (p *Parser) error(msg string) error {
	return &dupher.ParseError{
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

	decls, err := p.parseDecls()
	if err != nil {
		return nil, err
	}

	return &ProgramNode{
		Decls:    decls,
		Position: pos,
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
	return p.parseFuncDecl()
}

func (p *Parser) parseFuncDecl() (*FuncDeclNode, error) {
	pos, line, col := p.loc()

	async := p.consume(ASYNC)

	err := p.expect(DEF)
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
	if p.consume(ARROW) {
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
		Async:    async,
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

	err = p.expect(COLON)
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

func (p *Parser) parseType() (TypeNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case INT, BOOL, STR, FLOAT, BYTES:
		name := p.token.Text
		p.next()
		return &BasicTypeNode{Name: name, Position: pos, Line: line, Col: col}, nil

	case LIST:
		p.next()
		err := p.expect(OPEN_BRACKET)
		if err != nil {
			return nil, err
		}

		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_BRACKET)
		if err != nil {
			return nil, err
		}

		return &ListTypeNode{Elem: elem, Position: pos, Line: line, Col: col}, nil

	case TUPLE:
		p.next()
		err := p.expect(OPEN_BRACKET)
		if err != nil {
			return nil, err
		}

		types, err := p.parseTypeList()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_BRACKET)
		if err != nil {
			return nil, err
		}

		return &TupleTypeNode{Types: types, Position: pos, Line: line, Col: col}, nil

	case QUEUE:
		p.next()
		err := p.expect(OPEN_BRACKET)
		if err != nil {
			return nil, err
		}

		elem, err := p.parseType()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_BRACKET)
		if err != nil {
			return nil, err
		}

		return &QueueTypeNode{Elem: elem, Position: pos, Line: line, Col: col}, nil

	case IDENT:
		name := p.token.Text
		p.next()
		return &UserTypeNode{Name: name, Position: pos, Line: line, Col: col}, nil

	default:
		return nil, p.error("expected type")
	}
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

func (p *Parser) parseBlock() (BlockNode, error) {
	pos, line, col := p.loc()

	err := p.expect(COLON)
	if err != nil {
		return BlockNode{}, err
	}

	err = p.expect(INDENT)
	if err != nil {
		return BlockNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return BlockNode{}, err
	}

	err = p.expect(DEDENT)
	if err != nil {
		return BlockNode{}, err
	}

	return BlockNode{Stmts: stmts, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseStmts() ([]StmtNode, error) {
	var stmts []StmtNode

	for p.peek() != DEDENT && p.peek() != EOF && p.peek() != CASE {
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
	case IF:
		return p.parseIfStmt()
	case FOR, ASYNC:
		if p.peek() == ASYNC && p.peekAhead(1) == FOR {
			return p.parseForStmt()
		}
		if p.peek() == FOR {
			return p.parseForStmt()
		}
		return nil, p.error("unexpected async")
	case WHILE:
		return p.parseWhileStmt()
	case MATCH:
		return p.parseMatchStmt()
	case RETURN:
		return p.parseReturnStmt()
	case DPSLIO:
		if p.peekAhead(1) == DOT && p.peekAhead(2) == CREATE_TASK {
			return p.parseCreateTaskStmt()
		}
		return nil, p.error("unexpected dpslio")
	case AWAIT:
		if p.peekAhead(1) == IDENT && p.peekAhead(2) == DOT && p.peekAhead(3) == PUT {
			return p.parseQueuePutStmt()
		}
		return p.parseExprStmt()
	case IDENT:
		if p.peekAhead(1) == COLON {
			return p.parseVarDecl()
		}
		if p.peekAhead(1) == EQUAL {
			name := p.token.Text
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
		if p.peekAhead(1) == COMMA {
			names, err := p.parseIdentList()
			if err != nil {
				return nil, err
			}

			err = p.expect(EQUAL)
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
		return p.parseExprStmt()
	default:
		return p.parseExprStmt()
	}
}

func (p *Parser) parseVarDecl() (*VarDeclNode, error) {
	pos, line, col := p.loc()

	name, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	err = p.expect(COLON)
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

func (p *Parser) parseCreateTaskStmt() (*CreateTaskStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(DPSLIO)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(CREATE_TASK)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	call, err := p.parseCallExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	callNode, ok := call.(*CallExprNode)
	if !ok {
		return nil, p.error("expected call expression")
	}

	return &CreateTaskStmtNode{
		Call:     *callNode,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseQueuePutStmt() (*QueuePutStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	queueName := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(PUT)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &QueuePutStmtNode{
		Queue:    queueName,
		Value:    value,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseExprStmt() (*ExprStmtNode, error) {
	pos, line, col := p.loc()

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ExprStmtNode{
		X:        expr,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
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

	var elif *IfStmtNode
	var elseBlock *BlockNode

	if p.peek() == ELIF {
		elif, err = p.parseIfStmt()
		if err != nil {
			return nil, err
		}
	} else if p.consume(ELSE) {
		block, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		elseBlock = &block
	}

	return &IfStmtNode{
		Cond:     cond,
		Then:     then,
		Elif:     elif,
		Else:     elseBlock,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseForStmt() (*ForStmtNode, error) {
	pos, line, col := p.loc()

	async := p.consume(ASYNC)

	err := p.expect(FOR)
	if err != nil {
		return nil, err
	}

	key, err := p.parseIdent()
	if err != nil {
		return nil, err
	}

	var value *string
	if p.consume(COMMA) {
		val, err := p.parseIdent()
		if err != nil {
			return nil, err
		}
		value = &val.Name
	}

	err = p.expect(IN)
	if err != nil {
		return nil, err
	}

	var iter ExprNode
	if value != nil && p.peek() == ENUMERATE {
		p.next()
		err = p.expect(OPEN_PAREN)
		if err != nil {
			return nil, err
		}

		iter, err = p.parseExpr()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_PAREN)
		if err != nil {
			return nil, err
		}
	} else {
		iter, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ForStmtNode{
		Key:      key.Name,
		Value:    value,
		Iter:     iter,
		Body:     body,
		Async:    async,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseWhileStmt() (*WhileStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(WHILE)
	if err != nil {
		return nil, err
	}

	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &WhileStmtNode{
		Cond:     cond,
		Body:     body,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseMatchStmt() (*MatchStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(MATCH)
	if err != nil {
		return nil, err
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(COLON)
	if err != nil {
		return nil, err
	}

	err = p.expect(INDENT)
	if err != nil {
		return nil, err
	}

	cases, err := p.parseCases()
	if err != nil {
		return nil, err
	}

	err = p.expect(DEDENT)
	if err != nil {
		return nil, err
	}

	return &MatchStmtNode{
		Expr:     expr,
		Cases:    cases,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseCases() ([]CaseClauseNode, error) {
	var cases []CaseClauseNode

	for p.peek() == CASE {
		caseNode, err := p.parseCase()
		if err != nil {
			return nil, err
		}

		cases = append(cases, caseNode)
	}

	return cases, nil
}

func (p *Parser) parseCase() (CaseClauseNode, error) {
	pos, line, col := p.loc()

	err := p.expect(CASE)
	if err != nil {
		return CaseClauseNode{}, err
	}

	var pattern ExprNode
	isDefault := false

	if p.consume(UNDERSCORE) {
		isDefault = true
	} else {
		pattern, err = p.parseExpr()
		if err != nil {
			return CaseClauseNode{}, err
		}
	}

	err = p.expect(COLON)
	if err != nil {
		return CaseClauseNode{}, err
	}

	err = p.expect(INDENT)
	if err != nil {
		return CaseClauseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return CaseClauseNode{}, err
	}

	err = p.expect(DEDENT)
	if err != nil {
		return CaseClauseNode{}, err
	}

	return CaseClauseNode{
		Pattern:  pattern,
		Body:     stmts,
		Default:  isDefault,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseReturnStmt() (StmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(RETURN)
	if err != nil {
		return nil, err
	}

	if p.peek() == DEDENT || p.peek() == EOF {
		return &ReturnStmtNode{
			Result:   nil,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	expr, err := p.parseExprList()
	if err != nil {
		return nil, err
	}

	if len(expr) == 1 {
		return &ReturnStmtNode{
			Result:   expr[0],
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return &ReturnTupleStmtNode{
		Results:  expr,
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

func (p *Parser) parseExpr() (ExprNode, error) {
	return p.parseOrExpr()
}

func (p *Parser) parseOrExpr() (ExprNode, error) {
	left, err := p.parseAndExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == OR {
		op := p.token.Text
		p.next()

		right, err := p.parseAndExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseAndExpr() (ExprNode, error) {
	left, err := p.parseEqExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == AND {
		op := p.token.Text
		p.next()

		right, err := p.parseEqExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseEqExpr() (ExprNode, error) {
	left, err := p.parseRelExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == DOUBLE_EQUAL || p.peek() == NOT_EQUAL {
		op := p.token.Text
		p.next()

		right, err := p.parseRelExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseRelExpr() (ExprNode, error) {
	left, err := p.parseAddExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == LESS_THAN || p.peek() == GREATER_THAN {
		op := p.token.Text
		p.next()

		right, err := p.parseAddExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseAddExpr() (ExprNode, error) {
	left, err := p.parseMulExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == PLUS || p.peek() == MINUS {
		op := p.token.Text
		p.next()

		right, err := p.parseMulExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
			Y:        right,
			Position: leftPos,
			Line:     leftLine,
			Col:      leftCol,
		}
	}

	return left, nil
}

func (p *Parser) parseMulExpr() (ExprNode, error) {
	left, err := p.parseUnaryExpr()
	if err != nil {
		return nil, err
	}

	for p.peek() == ASTERISK || p.peek() == FORWARD_SLASH || p.peek() == PERCENT {
		op := p.token.Text
		p.next()

		right, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}

		leftPos, leftLine, leftCol := left.Loc()
		left = &BinaryExprNode{
			X:        left,
			Op:       op,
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

	if p.peek() == NOT || p.peek() == MINUS {
		op := p.token.Text
		p.next()

		expr, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}

		return &UnaryExprNode{
			Op:       op,
			X:        expr,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return p.parsePrimaryExpr()
}

func (p *Parser) parsePrimaryExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case IDENT:
		return p.parseIdentOrCall()
	case INT_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{Kind: LIT_INT, Value: value, Position: pos, Line: line, Col: col}, nil
	case FLOAT_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{Kind: LIT_FLOAT, Value: value, Position: pos, Line: line, Col: col}, nil
	case STRING_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{Kind: LIT_STRING, Value: value, Position: pos, Line: line, Col: col}, nil
	case TRUE, FALSE:
		value := p.token.Text
		p.next()
		return &BasicLitNode{Kind: LIT_BOOL, Value: value, Position: pos, Line: line, Col: col}, nil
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
	case OPEN_BRACKET:
		return p.parseListLiteral()
	case AWAIT:
		return p.parseAwaitExpr()
	case DPSLIO:
		return p.parseQueueExpr()
	case JSONMARSHAL:
		return p.parseJsonMarshal()
	case JSONUNMARSHAL:
		return p.parseJsonUnmarshal()
	default:
		return nil, p.error(fmt.Sprintf("unexpected token '%s'", p.token.Text))
	}
}

func (p *Parser) parseIdentOrCall() (ExprNode, error) {
	pos, line, col := p.loc()

	name := p.token.Text
	p.next()

	if p.peek() == OPEN_PAREN {
		p.next()

		args, err := p.parseArgs()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_PAREN)
		if err != nil {
			return nil, err
		}

		return &CallExprNode{
			Fun:      name,
			Args:     args,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	return &IdentNode{
		Name:     name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseCallExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	name := p.token.Text
	err := p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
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
		Fun:      name,
		Args:     args,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseAwaitExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	if p.peek() == IDENT && p.peekAhead(1) == DOT && p.peekAhead(2) == GET {
		queueName := p.token.Text
		p.next()
		p.expect(DOT)
		p.expect(GET)
		p.expect(OPEN_PAREN)
		p.expect(CLOSE_PAREN)

		return &QueueGetNode{
			Queue:    queueName,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	expr, err := p.parsePrimaryExpr()
	if err != nil {
		return nil, err
	}

	return &AwaitExprNode{
		X:        expr,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseQueueExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(DPSLIO)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(QUEUE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_BRACKET)
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_BRACKET)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	var size ExprNode
	if p.peek() != CLOSE_PAREN {
		size, err = p.parseExpr()
		if err != nil {
			return nil, err
		}
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &QueueExprNode{
		Type:     typ,
		Size:     size,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseJsonMarshal() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(JSONMARSHAL)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &JsonMarshalNode{
		Value:    value,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseJsonUnmarshal() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(JSONUNMARSHAL)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_BRACKET)
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_BRACKET)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	data, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &JsonUnmarshalNode{
		TargetType: typ,
		Data:       data,
		Position:   pos,
		Line:       line,
		Col:        col,
	}, nil
}

func (p *Parser) parseListLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_BRACKET)
	if err != nil {
		return nil, err
	}

	var elems []ExprNode
	if p.peek() != CLOSE_BRACKET {
		elems, err = p.parseExprList()
		if err != nil {
			return nil, err
		}
	}

	err = p.expect(CLOSE_BRACKET)
	if err != nil {
		return nil, err
	}

	return &ListLiteralNode{
		Elems:    elems,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseArgs() ([]ExprNode, error) {
	if p.peek() == CLOSE_PAREN {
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

func (p *Parser) parseIdent() (*IdentNode, error) {
	pos, line, col := p.loc()

	if p.peek() != IDENT {
		return nil, p.error("expected identifier")
	}

	name := p.token.Text
	p.next()

	return &IdentNode{
		Name:     name,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}
