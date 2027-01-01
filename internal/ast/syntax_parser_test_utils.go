package ast

import (
	"testing"

	"youpiteron.dev/white-monster-on-friday-night/internal/common"
	"youpiteron.dev/white-monster-on-friday-night/internal/lexer"
)

func makeToken(
	lexeme string,
	kind lexer.TokenKind,
	subkind any,
) lexer.Token {
	return lexer.Token{
		Lexeme:  lexeme,
		Kind:    kind,
		Subkind: subkind,
		Pos:     nil,
	}
}

func assertParsed(t *testing.T, parser *Parser, node any, message string) {
	common.AssertNotNilFatal(t, node, "%s", message)
	common.AssertLengthZero(t, parser.Errors, "unexpected errors: %v", parser.Errors)
}

func assertParseFailed(t *testing.T, parser *Parser, failed bool, message string) {
	common.AssertTrue(t, failed, "%s", message)
	common.AssertTrue(t, len(parser.Errors) > 0, "expected errors but got none")
}

func castAndAssertTypeIdentifier(t *testing.T, expr any, name string) *TypeIdentifier {
	typeIdentifier := common.AssertCastFatal[TypeIdentifier](
		t,
		expr,
		"expected TypeIdentifier, got %T",
		expr,
	)
	common.AssertEqual(
		t,
		typeIdentifier.Name,
		name,
		"expected TypeIdentifier name '%s', got '%s'",
		name,
		typeIdentifier.Name,
	)
	return typeIdentifier
}

func castAndAssertIntLiteral(t *testing.T, expr any, value int) *IntLiteral {
	lit := common.AssertCastFatal[IntLiteral](t, expr, "expected IntLiteral, got %T", expr)
	common.AssertEqual(t, lit.Value, value, "expected value %d, got %d", value, lit.Value)
	return lit
}

func castAndAssertIdentifier(t *testing.T, expr any, name string) *Identifier {
	id := common.AssertCastFatal[Identifier](t, expr, "expected Identifier, got %T", expr)
	common.AssertEqual(t, id.Name, name, "expected identifier name '%s', got '%s'", name, id.Name)
	return id
}

func castAndAssertMemberExpr(t *testing.T, expr any, property string) *MemberExpr {
	member := common.AssertCastFatal[MemberExpr](t, expr, "expected *MemberExpr, got %T", expr)
	common.AssertEqual(
		t,
		member.Property,
		property,
		"expected property '%s', got '%s'",
		property,
		member.Property,
	)
	return member
}
