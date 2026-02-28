package dython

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

func (p *Parser) peekAheadText(n int) string {
	idx := p.pos + n - 1
	if idx >= len(p.tokens) {
		return ""
	}

	return p.tokens[idx].Text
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
	switch p.peek() {
	case ASYNC:
		return p.parseFuncDecl()
	default:
		return nil, p.error(fmt.Sprintf("expected 'async' got '%s'", p.token.Text))
	}
}

func (p *Parser) parseType() (TypeNode, error) {
	pos, line, col := p.loc()

	var baseType TypeNode
	var err error

	switch p.peek() {
	case INT, BOOL, STR, FLOAT, BYTES:
		baseType, err = p.parseBasicType()
		if err != nil {
			return nil, err
		}
	case LIST:
		baseType, err = p.parseListType()
		if err != nil {
			return nil, err
		}
	case DICT:
		baseType, err = p.parseDictType()
		if err != nil {
			return nil, err
		}
	case DPSLIO:
		baseType, err = p.parseDpslioType()
		if err != nil {
			return nil, err
		}
	case IDENT:
		baseType, err = p.parseUserType()
		if err != nil {
			return nil, err
		}
	default:
		return nil, p.error(fmt.Sprintf("expected type got '%s'", p.token.Text))
	}

	if !p.consume(PIPE) {
		return baseType, nil
	}

	if err := p.expect(DSERROR); err != nil {
		return nil, err
	}

	return &ResultTypeNode{
		BaseType: baseType,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseBasicType() (TypeNode, error) {
	pos, line, col := p.loc()
	name := p.token.Text
	p.next()

	return &BasicTypeNode{Name: name, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseListType() (TypeNode, error) {
	pos, line, col := p.loc()
	p.next()

	err := p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	elem, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	return &ListTypeNode{Elem: elem, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseDictType() (TypeNode, error) {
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

	err = p.expect(COMMA)
	if err != nil {
		return nil, err
	}

	valType, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	return &DictTypeNode{
		Key:      keyType,
		Value:    valType,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseQueueType() (TypeNode, error) {
	pos, line, col := p.loc()

	err := p.expect(QUEUE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	elem, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
	if err != nil {
		return nil, err
	}

	return &QueueTypeNode{Elem: elem, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseDpslioType() (TypeNode, error) {
	err := p.expect(DPSLIO)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	switch p.peek() {
	case QUEUE:
		return p.parseQueueType()
	case LOCK:
		return p.parseLockType()
	case WAITGROUP:
		return p.parseWaitGroupType()
	default:
		return nil, p.error(
			fmt.Sprintf("expected 'Queue', 'Lock' or 'WaitGroup' got '%s'", p.token.Text),
		)
	}
}

func (p *Parser) parseLockType() (TypeNode, error) {
	pos, line, col := p.loc()

	err := p.expect(LOCK)
	if err != nil {
		return nil, err
	}

	return &LockTypeNode{Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseWaitGroupType() (TypeNode, error) {
	pos, line, col := p.loc()

	err := p.expect(WAITGROUP)
	if err != nil {
		return nil, err
	}

	return &WaitGroupTypeNode{Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseUserType() (TypeNode, error) {
	pos, line, col := p.loc()
	name := p.token.Text
	p.next()

	return &UserTypeNode{Name: name, Position: pos, Line: line, Col: col}, nil
}

func (p *Parser) parseFuncDecl() (*FuncDeclNode, error) {
	pos, line, col := p.loc()

	err := p.expect(ASYNC)
	if err != nil {
		return nil, err
	}

	err = p.expect(DEF)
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
	switch p.peek() {
	case IF:
		return p.parseIfStmt()
	case FOR:
		return p.parseForStmt()
	case WHILE:
		return p.parseWhileStmt()
	case MATCH:
		if p.peekAhead(1) == DPSLIO && p.peekAhead(2) == DOT && p.peekAhead(3) == SELECT {
			return p.parseSelectStmt()
		}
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

		if p.peekAhead(1) == IDENT && p.peekAhead(2) == DOT && p.peekAhead(3) == DONE {
			return p.parseDoneTaskGroupStmt()
		}
		if p.peekAhead(1) == IDENT && p.peekAhead(2) == DOT && p.peekAhead(3) == IDENT &&
			p.peekAheadText(3) == "wait" {
			return p.parseWaitTaskGroupStmt()
		}
		if p.peekAhead(1) == IDENT && p.peekAhead(2) == DOT && p.peekAhead(3) == ACQUIRE {
			return p.parseLockStmt()
		}
		if p.peekAhead(1) == IDENT && p.peekAhead(2) == DOT && p.peekAhead(3) == RELEASE {
			return p.parseUnlockStmt()
		}

		return p.parseExprStmt()
	case IDENT:
		switch p.peekAhead(1) {
		case DOT:
			if p.peekAhead(2) == IDENT && p.peekAheadText(2) == "add" {
				return p.parseAddTaskGroupStmt()
			}

			return p.parseExprStmt()
		case COLON:
			return p.parseVarDecl()
		case EQUAL:
			return p.parseAssignStmt()
		default:
			return p.parseExprStmt()
		}
	default:
		return p.parseExprStmt()
	}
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

	els, err := p.parseElseClause()
	if err != nil {
		return nil, err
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

func (p *Parser) parseElseClause() (*BlockNode, error) {
	if p.consume(ELIF) {
		pos, line, col := p.loc()

		cond, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		elif, err := p.parseElseClause()
		if err != nil {
			return nil, err
		}

		elifStmt := &IfStmtNode{
			Cond:     cond,
			Then:     body,
			Else:     elif,
			Position: pos,
			Line:     line,
			Col:      col,
		}

		return &BlockNode{
			Stmts:    []StmtNode{elifStmt},
			Position: elifStmt.Position,
			Line:     elifStmt.Line,
			Col:      elifStmt.Col,
		}, nil
	} else if p.consume(ELSE) {
		els, err := p.parseBlock()
		if err != nil {
			return nil, err
		}

		return &els, nil
	}

	return nil, nil
}

func (p *Parser) parseForStmt() (*ForStmtNode, error) {
	pos, line, col := p.loc()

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
		Async:    false,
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

	if p.peek() == IDENT && p.token.Text == "_" {
		p.next()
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

func (p *Parser) parseSelectStmt() (*SelectStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(MATCH)
	if err != nil {
		return nil, err
	}

	err = p.expect(DPSLIO)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(SELECT)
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

	cases, err := p.parseSelectCases()
	if err != nil {
		return nil, err
	}

	err = p.expect(DEDENT)
	if err != nil {
		return nil, err
	}

	return &SelectStmtNode{
		Cases:    cases,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseSelectCases() ([]SelectCaseNode, error) {
	var cases []SelectCaseNode

	for p.peek() == CASE {
		caseNode, err := p.parseSelectCase()
		if err != nil {
			return nil, err
		}

		cases = append(cases, caseNode)
	}

	return cases, nil
}

func (p *Parser) parseSelectCase() (SelectCaseNode, error) {
	pos, line, col := p.loc()

	err := p.expect(CASE)
	if err != nil {
		return SelectCaseNode{}, err
	}

	if p.peek() != IDENT || p.token.Text != "_" {
		return SelectCaseNode{}, p.error("expected '_'")
	}
	p.next()

	var op QueueOpNode
	isDefault := true

	if p.consume(IF) {
		isDefault = false
		op, err = p.parseQueueGetOp()
		if err != nil {
			return SelectCaseNode{}, err
		}
	}

	err = p.expect(COLON)
	if err != nil {
		return SelectCaseNode{}, err
	}

	err = p.expect(INDENT)
	if err != nil {
		return SelectCaseNode{}, err
	}

	stmts, err := p.parseStmts()
	if err != nil {
		return SelectCaseNode{}, err
	}

	err = p.expect(DEDENT)
	if err != nil {
		return SelectCaseNode{}, err
	}

	return SelectCaseNode{
		Op:       op,
		Body:     stmts,
		Default:  isDefault,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseQueueGetOp() (QueueOpNode, error) {
	pos, line, col := p.loc()

	if p.peek() == IDENT && p.peekAhead(1) == WALRUS {
		name := p.token.Text
		p.next()

		err := p.expect(WALRUS)
		if err != nil {
			return nil, err
		}

		err = p.expect(AWAIT)
		if err != nil {
			return nil, err
		}

		queue := p.token.Text
		err = p.expect(IDENT)
		if err != nil {
			return nil, err
		}

		err = p.expect(DOT)
		if err != nil {
			return nil, err
		}

		err = p.expect(GET)
		if err != nil {
			return nil, err
		}

		err = p.expect(OPEN_PAREN)
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_PAREN)
		if err != nil {
			return nil, err
		}

		return &QueueGetAssignOpNode{
			Name:     name,
			Queue:    queue,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil
	}

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	queue := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(GET)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &QueueGetOpNode{
		Queue:    queue,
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

	result, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &ReturnStmtNode{
		Result:   result,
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

func (p *Parser) parseAddTaskGroupStmt() (*AddTaskGroupStmtNode, error) {
	pos, line, col := p.loc()

	groupName := p.token.Text
	err := p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	if p.peek() != IDENT || p.token.Text != "add" {
		return nil, p.error(fmt.Sprintf("expected 'add' got '%s'", p.token.Text))
	}
	p.next()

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

	return &AddTaskGroupStmtNode{
		Group:    groupName,
		Value:    value,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseWaitTaskGroupStmt() (*WaitTaskGroupStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	groupName := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	if p.peek() != IDENT || p.token.Text != "wait" {
		return nil, p.error(fmt.Sprintf("expected 'wait' got '%s'", p.token.Text))
	}
	p.next()

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &WaitTaskGroupStmtNode{
		Group:    groupName,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseDoneTaskGroupStmt() (*DoneTaskGroupStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	groupName := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DONE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &DoneTaskGroupStmtNode{
		Group:    groupName,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseLockStmt() (*LockStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	identName := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(ACQUIRE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &LockStmtNode{
		Ident:    identName,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseUnlockStmt() (*UnlockStmtNode, error) {
	pos, line, col := p.loc()

	err := p.expect(AWAIT)
	if err != nil {
		return nil, err
	}

	identName := p.token.Text
	err = p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	err = p.expect(RELEASE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &UnlockStmtNode{
		Ident:    identName,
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

func (p *Parser) parseAssignStmt() (*AssignStmtNode, error) {
	pos, line, col := p.loc()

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
	switch p.peek() {
	case IDENT:
		if p.peekAhead(1) == OPEN_PAREN || p.peekAhead(1) == OPEN_SQUARE {
			return p.parseCallExpr()
		}

		return p.parseIdent()
	case INT_LIT, FLOAT_LIT, STRING_LIT, BYTES_LIT, TRUE, FALSE:
		return p.parseLiteral()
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
	case OPEN_SQUARE:
		return p.parseListLiteral()
	case OPEN_CURLY:
		return p.parseDictLiteral()
	case AWAIT:
		return p.parseAwaitCallExpr()
	case DPSLIO:
		return p.parseDpslioExpr()
	case ISINSTANCE:
		return p.parseIsInstance()
	default:
		return nil, p.error(fmt.Sprintf("unexpected token '%s'", p.token.Text))
	}
}

func (p *Parser) parseLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	switch p.peek() {
	case INT_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_INT,
			Value:    value,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case FLOAT_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_FLOAT,
			Value:    value,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case STRING_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_STRING,
			Value:    value,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case BYTES_LIT:
		value := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_BYTES,
			Value:    value,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	case TRUE, FALSE:
		value := p.token.Text
		p.next()
		return &BasicLitNode{
			Kind:     LIT_BOOL,
			Value:    value,
			Position: pos,
			Line:     line,
			Col:      col,
		}, nil

	default:
		return nil, p.error(fmt.Sprintf("expected literal got '%s'", p.token.Text))
	}
}

func (p *Parser) parseCallExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	name := p.token.Text
	err := p.expect(IDENT)
	if err != nil {
		return nil, err
	}

	var typeParam TypeNode

	if p.peek() == OPEN_SQUARE {
		p.next()

		typeParam, err = p.parseType()
		if err != nil {
			return nil, err
		}

		err = p.expect(CLOSE_SQUARE)
		if err != nil {
			return nil, err
		}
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
		Fun:       name,
		TypeParam: typeParam,
		Args:      args,
		Position:  pos,
		Line:      line,
		Col:       col,
	}, nil
}

func (p *Parser) parseAwaitCallExpr() (ExprNode, error) {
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

	expr, err := p.parseCallExpr()
	if err != nil {
		return nil, err
	}

	callNode, ok := expr.(*CallExprNode)
	if !ok {
		return nil, p.error("await statement requires a function call")
	}

	return &AwaitCallExprNode{
		X:        *callNode,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseDpslioExpr() (ExprNode, error) {
	err := p.expect(DPSLIO)
	if err != nil {
		return nil, err
	}

	err = p.expect(DOT)
	if err != nil {
		return nil, err
	}

	switch p.peek() {
	case QUEUE:
		return p.parseQueueExpr()
	case LOCK:
		return p.parseLockExpr()
	case WAITGROUP:
		return p.parseWaitGroupExpr()
	default:
		return nil, p.error(
			fmt.Sprintf("expected 'Queue', 'Lock' or 'WaitGroup' got '%s'", p.token.Text),
		)
	}
}

func (p *Parser) parseQueueExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(QUEUE)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_SQUARE)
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

func (p *Parser) parseLockExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(LOCK)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &LockExprNode{
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseWaitGroupExpr() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(WAITGROUP)
	if err != nil {
		return nil, err
	}

	err = p.expect(OPEN_PAREN)
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &WaitGroupExprNode{
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseIsInstance() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(ISINSTANCE)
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

	err = p.expect(COMMA)
	if err != nil {
		return nil, err
	}

	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}

	err = p.expect(CLOSE_PAREN)
	if err != nil {
		return nil, err
	}

	return &IsInstanceNode{
		Value:    value,
		Type:     typ,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseListLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_SQUARE)
	if err != nil {
		return nil, err
	}

	var elems []ExprNode
	if p.peek() != CLOSE_SQUARE {
		elems, err = p.parseExprList()
		if err != nil {
			return nil, err
		}
	}

	err = p.expect(CLOSE_SQUARE)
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

func (p *Parser) parseDictLiteral() (ExprNode, error) {
	pos, line, col := p.loc()

	err := p.expect(OPEN_CURLY)
	if err != nil {
		return nil, err
	}

	var keys []ExprNode
	var values []ExprNode

	if p.peek() != CLOSE_CURLY {
		keys, values, err = p.parseKVList()
		if err != nil {
			return nil, err
		}
	}

	err = p.expect(CLOSE_CURLY)
	if err != nil {
		return nil, err
	}

	return &DictLiteralNode{
		Keys:     keys,
		Values:   values,
		Position: pos,
		Line:     line,
		Col:      col,
	}, nil
}

func (p *Parser) parseKVList() ([]ExprNode, []ExprNode, error) {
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

		key, err = p.parseExpr()
		if err != nil {
			return nil, nil, err
		}

		err = p.expect(COLON)
		if err != nil {
			return nil, nil, err
		}

		value, err = p.parseExpr()
		if err != nil {
			return nil, nil, err
		}

		keys = append(keys, key)
		values = append(values, value)
	}

	return keys, values, nil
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
		return nil, p.error(fmt.Sprintf("expected identifier got '%s'", p.token.Text))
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

func (p *Parser) isBinaryOp(op TokenKind) bool {
	return op == PLUS || op == MINUS || op == ASTERISK || op == FORWARD_SLASH ||
		op == PERCENT ||
		op == DOUBLE_EQUAL ||
		op == NOT_EQUAL ||
		op == LESS_THAN ||
		op == GREATER_THAN ||
		op == AND ||
		op == OR
}

func (p *Parser) precedence(op TokenKind) int {
	switch op {
	case OR:
		return 1
	case AND:
		return 2
	case DOUBLE_EQUAL, NOT_EQUAL:
		return 3
	case LESS_THAN, GREATER_THAN:
		return 4
	case PLUS, MINUS:
		return 5
	case ASTERISK, FORWARD_SLASH, PERCENT:
		return 6
	default:
		return 0
	}
}
