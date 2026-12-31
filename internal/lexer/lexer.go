package lexer

import (
	"fmt"

	"youpiteron.dev/white-monster-on-friday-night/internal/common"
)

// ---------- Lexer ----------

type LexerState int

const (
	StateInitial LexerState = iota
	StateIdentifier
	StateInteger
	StateFloat
	StateString
	StateOperator
)

type LexResult struct {
	Tokens []Token
	Errors []common.Error
}

type Lexer struct {
	input string
	idx   int
	line  int
	col   int

	state    LexerState
	buf      string
	startPos *common.BasePos
}

func NewLexer() *Lexer {
	return &Lexer{}
}

func (l *Lexer) Lex(input string) LexResult {
	l.reset(input)

	var tokens []Token
	var errors []common.Error

	for !l.eof() {
		ch := l.peek()

		switch l.state {

		case StateInitial:
			// whitespace
			if isWs(ch) {
				l.next()
				continue
			}

			// punctuator
			if subkind, ok := punctuatorSubkind(ch); ok {
				pos := l.posSpan(1)
				l.next()
				tokens = append(tokens, Token{
					Lexeme:  string(ch),
					Kind:    Punctuator,
					Subkind: subkind,
					Pos:     &pos,
				})
				continue
			}

			// operator
			if isOperatorStart(ch) {
				l.state = StateOperator
				l.startPos = l.capturePos()
				l.buf = string(ch)
				l.next()
				continue
			}

			// string
			if isQuote(ch) {
				l.state = StateString
				l.startPos = l.capturePos()
				l.next()
				continue
			}

			// number
			if isDigit(ch) {
				l.state = StateInteger
				l.startPos = l.capturePos()
				continue
			}

			// identifier
			if isIdentStart(ch) {
				l.state = StateIdentifier
				l.startPos = l.capturePos()
				l.buf = string(ch)
				l.next()
				continue
			}

			// unexpected character
			pos := l.posSpan(1)
			errors = append(errors, common.Error{
				Message: fmt.Sprintf("unexpected symbol '%c'", ch),
				Pos:     &pos,
			})
			l.next()
			continue

		case StateIdentifier:
			if !l.eof() && isIdentContinue(l.peek()) {
				l.buf += string(l.next())
				continue
			}

			// finalize identifier / keyword
			if tok, err := l.flushIdentifier(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}

			l.state = StateInitial
			l.buf = ""
			l.startPos = nil
			continue

		case StateInteger:
			if !l.eof() && isDigit(l.peek()) {
				l.buf += string(l.next())
				continue
			}

			if !l.eof() && l.peek() == '.' {
				l.state = StateFloat
				l.buf += string(l.next())
				continue
			}

			if tok, err := l.flushInteger(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}

			l.state = StateInitial
			l.buf = ""
			l.startPos = nil
			continue

		case StateFloat:
			if !l.eof() && isDigit(l.peek()) {
				l.buf += string(l.next())
				continue
			}

			if tok, err := l.flushFloat(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}

			l.state = StateInitial
			l.buf = ""
			l.startPos = nil
			continue

		case StateString:
			if l.eof() {
				pos := l.finishPos(*l.startPos, len(l.buf))
				errors = append(errors, common.Error{
					Message: "Unexpected end of input: unterminated string literal",
					Pos:     &pos,
				})
				l.state = StateInitial
				l.buf = ""
				l.startPos = nil
				continue
			}

			if (len(l.buf) > 0 && l.buf[len(l.buf)-1] == '\\') || !isQuote(l.peek()) {
				l.buf += string(l.next())
				continue
			}

			if tok, err := l.flushString(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}
			l.next()
			l.state = StateInitial
			l.buf = ""
			l.startPos = nil
			continue

		case StateOperator:
			if !l.eof() && isOperatorContinue(l.peek()) {
				l.buf += string(l.next())
				continue
			}
			if tok, err := l.flushOperator(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}
			l.state = StateInitial
			l.buf = ""
			l.startPos = nil
			continue
		}
	}

	// final buffer flush
	if l.buf != "" && l.startPos != nil {
		switch l.state {
		case StateIdentifier:
			if tok, err := l.flushIdentifier(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}
		case StateInteger:
			if tok, err := l.flushInteger(); tok != nil {
				tokens = append(tokens, *tok)
			} else if err != nil {
				errors = append(errors, *err)
			}
		}
	}

	return LexResult{Tokens: tokens, Errors: errors}
}

// ---------- Flushers ----------

func (l *Lexer) flushIdentifier() (*Token, *common.Error) {
	if l.startPos == nil {
		return nil, nil
	}

	lex := l.buf
	pos := l.finishPos(*l.startPos, len(lex))

	// keywords
	if lex == "return" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordReturn,
			Pos:     &pos,
		}, nil
	}
	if lex == "const" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordConst,
			Pos:     &pos,
		}, nil
	}
	if lex == "var" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordVar,
			Pos:     &pos,
		}, nil
	}
	if lex == "function" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordFunction,
			Pos:     &pos,
		}, nil
	}
	if lex == "if" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordIf,
			Pos:     &pos,
		}, nil
	}
	if lex == "else" {
		return &Token{
			Lexeme:  lex,
			Kind:    Keyword,
			Subkind: KeywordElse,
			Pos:     &pos,
		}, nil
	}

	// constants
	if lex == "true" {
		return &Token{
			Lexeme:  lex,
			Kind:    Constant,
			Subkind: Boolean,
			Pos:     &pos,
		}, nil
	}
	if lex == "false" {
		return &Token{
			Lexeme:  lex,
			Kind:    Constant,
			Subkind: Boolean,
			Pos:     &pos,
		}, nil
	}
	if lex == "null" {
		return &Token{
			Lexeme:  lex,
			Kind:    Constant,
			Subkind: Null,
			Pos:     &pos,
		}, nil
	}

	if subkind, ok := typeSubkind(lex); ok {
		return &Token{
			Lexeme:  lex,
			Kind:    Type,
			Subkind: subkind,
			Pos:     &pos,
		}, nil
	}

	// identifier
	return &Token{
		Lexeme:  lex,
		Kind:    Identifier,
		Subkind: IdentifierName,
		Pos:     &pos,
	}, nil
}

func (l *Lexer) flushOperator() (*Token, *common.Error) {
	if l.startPos == nil {
		return nil, nil
	}

	lex := l.buf
	pos := l.finishPos(*l.startPos, len(lex))

	// punctuator '='
	if lex == "=" {
		return &Token{
			Lexeme:  lex,
			Kind:    Punctuator,
			Subkind: Assign,
			Pos:     &pos,
		}, nil
	}

	if op, ok := operatorSubkind(lex); ok {
		return &Token{
			Lexeme:  lex,
			Kind:    Operator,
			Subkind: op,
			Pos:     &pos,
		}, nil
	}
	return nil, &common.Error{Message: fmt.Sprintf("invalid operator: %s", lex), Pos: &pos}
}

func (l *Lexer) flushInteger() (*Token, *common.Error) {
	if l.startPos == nil {
		return nil, nil
	}

	lex := l.buf
	pos := l.finishPos(*l.startPos, len(lex))

	return &Token{
		Lexeme:  lex,
		Kind:    Constant,
		Subkind: Int,
		Pos:     &pos,
	}, nil
}

func (l *Lexer) flushFloat() (*Token, *common.Error) {
	if l.startPos == nil {
		return nil, nil
	}

	lex := l.buf
	pos := l.finishPos(*l.startPos, len(lex))

	return &Token{
		Lexeme:  lex,
		Kind:    Constant,
		Subkind: Float,
		Pos:     &pos,
	}, nil
}

func (l *Lexer) flushString() (*Token, *common.Error) {
	if l.startPos == nil {
		return nil, nil
	}

	lex := l.buf
	pos := l.finishPos(*l.startPos, len(lex))

	return &Token{
		Lexeme:  lex,
		Kind:    Constant,
		Subkind: String,
		Pos:     &pos,
	}, nil
}

// ---------- Helpers ----------

func isWs(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		ch == '_'
}

func isIdentStart(ch byte) bool {
	return isLetter(ch)
}

func isIdentContinue(ch byte) bool {
	return isLetter(ch) || isDigit(ch)
}

func isOperatorStart(ch byte) bool {
	return ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '=' || ch == '!' ||
		ch == '>' ||
		ch == '<' ||
		ch == '&' ||
		ch == '|' ||
		ch == '.'
}

func isOperatorContinue(ch byte) bool {
	return ch == '=' || ch == '&' || ch == '|' || ch == '.'
}

func isQuote(ch byte) bool {
	return ch == '"'
}

func punctuatorSubkind(ch byte) (PunctuatorSubkind, bool) {
	switch ch {
	// assign '=' punctuator is handled in flushOperator
	case '{':
		return BlockStart, true
	case '}':
		return BlockEnd, true
	case '(':
		return ParenOpen, true
	case ')':
		return ParenClose, true
	case ';':
		return StatementEnd, true
	case ',':
		return Comma, true
	case ':':
		return Colon, true
	case '[':
		return BracketOpen, true
	case ']':
		return BracketClose, true
	}
	return 0, false
}

func operatorSubkind(lex string) (OperatorSubkind, bool) {
	switch lex {
	case ".":
		return OperatorDot, true
	case "+":
		return OperatorPlus, true
	case "-":
		return OperatorMinus, true
	case "*":
		return OperatorStar, true
	case "/":
		return OperatorSlash, true
	case "==":
		return OperatorEqual, true
	case "!=":
		return OperatorNotEqual, true
	case ">":
		return OperatorGreater, true
	case ">=":
		return OperatorGreaterEqual, true
	case "<":
		return OperatorLess, true
	case "<=":
		return OperatorLessEqual, true
	case "&&":
		return OperatorAnd, true
	case "||":
		return OperatorOr, true
	case "...":
		return OperatorRest, true
	default:
		return 0, false
	}
}

func typeSubkind(lex string) (TypeSubkind, bool) {
	switch lex {
	case "Int":
		return TypeInt, true
	case "Float":
		return TypeFloat, true
	case "String":
		return TypeString, true
	case "Bool":
		return TypeBool, true
	case "null":
		return TypeNull, true
	case "void":
		return TypeVoid, true
	}
	return 0, false
}

// ---------- Cursor management ----------

func (l *Lexer) eof() bool {
	return l.idx >= len(l.input)
}

func (l *Lexer) peek() byte {
	return l.input[l.idx]
}

func (l *Lexer) next() byte {
	ch := l.input[l.idx]
	l.idx++

	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}

	return ch
}

// ---------- Position helpers ----------

func (l *Lexer) posSpan(length int) common.SourcePos {
	return common.SourcePos{
		BasePos: common.BasePos{
			Offset: l.idx,
			Line:   l.line,
			Column: l.col,
		},
		Length: length,
	}
}

func (l *Lexer) capturePos() *common.BasePos {
	return &common.BasePos{
		Offset: l.idx,
		Line:   l.line,
		Column: l.col,
	}
}

func (l *Lexer) finishPos(start common.BasePos, length int) common.SourcePos {
	return common.SourcePos{
		BasePos: common.BasePos{
			Offset: start.Offset,
			Line:   start.Line,
			Column: start.Column,
		},
		Length: length,
	}
}

// ---------- Reset ----------

func (l *Lexer) reset(input string) {
	l.input = input
	l.idx = 0
	l.line = 1
	l.col = 1
	l.state = StateInitial
	l.buf = ""
	l.startPos = nil
}
