package ast

import (
	"testing"

	"youpiteron.dev/white-monster-on-friday-night/internal/common"
	"youpiteron.dev/white-monster-on-friday-night/internal/lexer"
)

// ---------- ParseDeclaration Tests ----------

func TestParseDeclaration_VarWithTypeAndValue(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("var", lexer.Keyword, lexer.KeywordVar),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("int", lexer.Identifier, lexer.IdentifierName),
		makeToken("=", lexer.Punctuator, lexer.Assign),
		makeToken("42", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseDeclaration()

	assertParsed(t, parser, decl, "expected declaration but got nil")
	common.AssertTrue(t, decl.IsMutable, "expected IsMutable to be true")
	common.AssertTrue(t, decl.IsTyped, "expected IsTyped to be true")
	castAndAssertTypeIdentifier(t, decl.TypeOf, "int")
	common.AssertEqual(
		t,
		decl.Identifier.Name,
		"x",
		"expected identifier name 'x', got '%s'",
		decl.Identifier.Name,
	)
	common.AssertNotNil(t, decl.Value, "expected value but got nil")
}

func TestParseDeclaration_ConstWithoutType(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("const", lexer.Keyword, lexer.KeywordConst),
		makeToken("y", lexer.Identifier, lexer.IdentifierName),
		makeToken("=", lexer.Punctuator, lexer.Assign),
		makeToken("true", lexer.Constant, lexer.Boolean),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseDeclaration()

	assertParsed(t, parser, decl, "expected declaration but got nil")
	common.AssertFalse(t, decl.IsMutable, "expected IsMutable to be false")
	common.AssertFalse(t, decl.IsTyped, "expected IsTyped to be false")
	common.AssertEqual(
		t,
		decl.Identifier.Name,
		"y",
		"expected identifier name 'y', got '%s'",
		decl.Identifier.Name,
	)
}

func TestParseDeclaration_VarWithoutValue(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("var", lexer.Keyword, lexer.KeywordVar),
		makeToken("z", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("bool", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseDeclaration()

	assertParsed(t, parser, decl, "expected declaration but got nil")
	common.AssertTrue(t, decl.Value == nil, "expected Value to be nil")
	castAndAssertTypeIdentifier(t, decl.TypeOf, "bool")
}

func TestParseDeclaration_MissingIdentifier(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("var", lexer.Keyword, lexer.KeywordVar),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseDeclaration()

	assertParseFailed(t, parser, decl == nil, "expected nil declaration due to missing identifier")
}

// ---------- ParseFunction Tests ----------

func TestParseFunction_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("function", lexer.Keyword, lexer.KeywordFunction),
		makeToken("add", lexer.Identifier, lexer.IdentifierName),
		makeToken("(", lexer.Punctuator, lexer.ParenOpen),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("int", lexer.Identifier, lexer.IdentifierName),
		makeToken(")", lexer.Punctuator, lexer.ParenClose),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("int", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	fnStmt := parser.ParseFunction()

	assertParsed(t, parser, fnStmt, "expected function but got nil")
	fn := common.AssertCastFatal[Function](t, fnStmt, "expected *Function, got %T", fnStmt)
	common.AssertEqual(t, fn.Name, "add", "expected function name 'add', got '%s'", fn.Name)
	common.AssertEqual(t, len(fn.Params), 1, "expected 1 parameter, got %d", len(fn.Params))
	castAndAssertTypeIdentifier(t, fn.ReturnType, "int")
}

// ---------- ParseReturn Tests ----------

func TestParseReturn_WithValue(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("return", lexer.Keyword, lexer.KeywordReturn),
		makeToken("42", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	retStmt := parser.ParseReturn()

	assertParsed(t, parser, retStmt, "expected return statement but got nil")
	ret := common.AssertCastFatal[Return](t, retStmt, "expected *Return, got %T", retStmt)
	common.AssertNotNil(t, ret.Value, "expected return value but got nil")
}

// ---------- ParseAssignment Tests ----------

func TestParseAssignment_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken("=", lexer.Punctuator, lexer.Assign),
		makeToken("10", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	assign := parser.ParseAssignment()

	assertParsed(t, parser, assign, "expected assignment but got nil")
	common.AssertEqual(
		t,
		assign.Identifier.Name,
		"x",
		"expected identifier name 'x', got '%s'",
		assign.Identifier.Name,
	)
	value := castAndAssertIntLiteral(t, assign.Value, 10)
	common.AssertFalse(t, value.IsStatement, "expected IsStatement to be false")
}

// ---------- ParseExpression Tests ----------

func TestParseExpression_Identifier(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	expr := parser.ParseExpression(false)

	assertParsed(t, parser, expr, "expected expression but got nil")
}

// ---------- ParseCallExpr Tests ----------

func TestParseCallExpr_NoArguments(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("foo", lexer.Identifier, lexer.IdentifierName),
		makeToken("(", lexer.Punctuator, lexer.ParenOpen),
		makeToken(")", lexer.Punctuator, lexer.ParenClose),
	}

	parser := NewParser(tokens)
	callExpr := parser.ParseCallExpr()

	assertParsed(t, parser, callExpr, "expected call expression but got nil")
	common.AssertEqual(
		t,
		callExpr.Identifier.Name,
		"foo",
		"expected identifier name 'foo', got '%s'",
		callExpr.Identifier.Name,
	)
	common.AssertEqual(
		t,
		len(callExpr.Arguments),
		0,
		"expected 0 arguments, got %d",
		len(callExpr.Arguments),
	)
}

// ---------- ParseMultiplicativeExpr Tests ----------

func TestParseMultiplicativeExpr_IntLiteral(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("123", lexer.Constant, lexer.Int),
		makeToken("*", lexer.Operator, lexer.OperatorStar),
		makeToken("456", lexer.Constant, lexer.Int),
	}

	parser := NewParser(tokens)
	multExpr := parser.ParseMultiplicativeExpr(true)

	assertParsed(t, parser, multExpr, "expected multiplicative expression but got nil")
	binExpr := common.AssertCastFatal[BinaryExpr](
		t,
		multExpr,
		"expected BinaryExpr, got %T",
		multExpr,
	)
	common.AssertEqual(
		t,
		binExpr.Operator,
		lexer.OperatorStar,
		"expected operator *, got %v",
		binExpr.Operator,
	)
	common.AssertTrue(t, binExpr.IsStatement, "expected IsStatement to be true")

	left := castAndAssertIntLiteral(t, binExpr.Left, 123)
	common.AssertTrue(t, left.IsStatement, "expected IsStatement to be true")

	right := castAndAssertIntLiteral(t, binExpr.Right, 456)
	common.AssertTrue(t, right.IsStatement, "expected IsStatement to be true")
}

// ---------- ParseIntLiteral Tests ----------

func TestParseIntLiteral_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("456", lexer.Constant, lexer.Int),
	}

	parser := NewParser(tokens)
	lit := parser.ParseIntLiteral(false)

	assertParsed(t, parser, lit, "expected int literal but got nil")
	common.AssertEqual(t, lit.Value, 456, "expected value 456, got %d", lit.Value)
}

// ---------- ParseBoolLiteral Tests ----------

func TestParseBoolLiteral_True(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("true", lexer.Constant, lexer.Boolean),
	}

	parser := NewParser(tokens)
	lit := parser.ParseBoolLiteral(false)

	assertParsed(t, parser, lit, "expected bool literal but got nil")
	common.AssertTrue(t, lit.Value, "expected value to be true")
}

// ---------- ParseNullLiteral Tests ----------

func TestParseNullLiteral_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("null", lexer.Constant, lexer.Null),
	}

	parser := NewParser(tokens)
	lit := parser.ParseNullLiteral(false)

	assertParsed(t, parser, lit, "expected null literal but got nil")
}

// ---------- ParseIdentifier Tests ----------

func TestParseIdentifier_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("myVar", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	id := parser.ParseIdentifier(false)

	assertParsed(t, parser, id, "expected identifier but got nil")
	common.AssertEqual(t, id.Name, "myVar", "expected name 'myVar', got '%s'", id.Name)
}

// ---------- ParseParam Tests ----------

func TestParseParam_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("int", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	param := parser.ParseParam()

	assertParsed(t, parser, param, "expected parameter but got nil")
	common.AssertEqual(t, param.Name, "x", "expected parameter name 'x', got '%s'", param.Name)
	castAndAssertTypeIdentifier(t, param.TypeOf, "int")
}

// ---------- ParseBody Tests ----------

func TestParseBody_WithStatement(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("return", lexer.Keyword, lexer.KeywordReturn),
		makeToken("1", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	body := parser.ParseBody()

	assertParsed(t, parser, body, "expected body but got nil")
	common.AssertEqual(t, len(body), 1, "expected 1 statement, got %d", len(body))
}

// ---------- ParseProgram Tests ----------

func TestParseProgram_Empty(t *testing.T) {
	tokens := []lexer.Token{}

	parser := NewParser(tokens)
	program := parser.ParseProgram()

	common.AssertNotNilFatal(t, program, "expected program but got nil")
	common.AssertEqual(
		t,
		len(program.Statements),
		0,
		"expected 0 statements, got %d",
		len(program.Statements),
	)
}

// ---------- ParseStatement Tests ----------

func TestParseStatement_Expression(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("42", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	stmt := parser.ParseStatement()

	assertParsed(t, parser, stmt, "expected statement but got nil")
	castAndAssertIntLiteral(t, stmt, 42)
}

// ---------- ParseTypeExpression Tests ----------

func TestParseTypeExpression_NamedType(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	typeExpr := parser.ParseTypeExpression()

	assertParsed(t, parser, typeExpr, "expected type expression but got nil")
	typeId := castAndAssertTypeIdentifier(t, typeExpr, "Int")
	common.AssertFalse(t, typeId.IsArray, "expected IsArray to be false")
}

func TestParseTypeExpression_ArrayType(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
		makeToken("[", lexer.Punctuator, lexer.BracketOpen),
		makeToken("]", lexer.Punctuator, lexer.BracketClose),
	}

	parser := NewParser(tokens)
	typeExpr := parser.ParseTypeExpression()

	assertParsed(t, parser, typeExpr, "expected type expression but got nil")
	typeId := castAndAssertTypeIdentifier(t, typeExpr, "Int")
	common.AssertTrue(t, typeId.IsArray, "expected IsArray to be true")
}

func TestParseTypeExpression_BuiltinTypeToken(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("Int", lexer.Type, lexer.TypeInt),
	}

	parser := NewParser(tokens)
	typeExpr := parser.ParseTypeExpression()

	assertParsed(t, parser, typeExpr, "expected type expression but got nil")
	castAndAssertTypeIdentifier(t, typeExpr, "Int")
}

func TestParseTypeExpression_MissingType(t *testing.T) {
	parser := NewParser([]lexer.Token{})
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("expected parse error for missing type, panicked: %v", recovered)
		}
	}()
	typeExpr := parser.ParseTypeExpression()

	assertParseFailed(t, parser, typeExpr == nil, "expected nil type expression for missing type")
}

func TestParseDeclaration_NamedTypeAnnotation(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("var", lexer.Keyword, lexer.KeywordVar),
		makeToken("p", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseDeclaration()

	assertParsed(t, parser, decl, "expected declaration but got nil")
	common.AssertTrue(t, decl.IsTyped, "expected IsTyped to be true")
	castAndAssertTypeIdentifier(t, decl.TypeOf, "Point")
}

// ---------- ParseTypeDeclaration Tests ----------

func TestParseTypeDeclaration_WithProperties(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("y", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseTypeDeclaration()

	assertParsed(t, parser, decl, "expected type declaration but got nil")
	common.AssertEqual(t, decl.Name, "Point", "expected type name 'Point', got '%s'", decl.Name)
	common.AssertEqual(
		t,
		len(decl.Properties),
		2,
		"expected 2 properties, got %d",
		len(decl.Properties),
	)
	if len(decl.Properties) < 2 {
		return
	}
	common.AssertEqual(
		t,
		decl.Properties[0].Name,
		"x",
		"expected first property 'x', got '%s'",
		decl.Properties[0].Name,
	)
	castAndAssertTypeIdentifier(t, decl.Properties[0].TypeOf, "Int")
	common.AssertEqual(
		t,
		decl.Properties[1].Name,
		"y",
		"expected second property 'y', got '%s'",
		decl.Properties[1].Name,
	)
	castAndAssertTypeIdentifier(t, decl.Properties[1].TypeOf, "Int")
}

func TestParseTypeDeclaration_Empty(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("Empty", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseTypeDeclaration()

	assertParsed(t, parser, decl, "expected type declaration but got nil")
	common.AssertEqual(t, decl.Name, "Empty", "expected type name 'Empty', got '%s'", decl.Name)
	common.AssertEqual(
		t,
		len(decl.Properties),
		0,
		"expected 0 properties, got %d",
		len(decl.Properties),
	)
}

func TestParseTypeDeclaration_ArrayProperty(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("Bag", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("items", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
		makeToken("[", lexer.Punctuator, lexer.BracketOpen),
		makeToken("]", lexer.Punctuator, lexer.BracketClose),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseTypeDeclaration()

	assertParsed(t, parser, decl, "expected type declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Properties),
		1,
		"expected 1 property, got %d",
		len(decl.Properties),
	)
	if len(decl.Properties) < 1 {
		return
	}
	typeId := castAndAssertTypeIdentifier(t, decl.Properties[0].TypeOf, "Int")
	common.AssertTrue(t, typeId.IsArray, "expected array type for items")
}

func TestParseTypeDeclaration_MissingName(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseTypeDeclaration()

	assertParseFailed(t, parser, decl == nil, "expected nil type declaration due to missing name")
}

func TestParseStatement_TypeDeclaration(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("Int", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	stmt := parser.ParseStatement()

	assertParsed(t, parser, stmt, "expected statement but got nil")
	decl := common.AssertCastFatal[TypeDeclaration](
		t,
		stmt,
		"expected *TypeDeclaration, got %T",
		stmt,
	)
	common.AssertEqual(t, decl.Name, "Point", "expected type name 'Point', got '%s'", decl.Name)
}

// ---------- ParseObjectDeclaration Tests ----------

func TestParseObjectDeclaration_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("1", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(t, decl.Name, "a", "expected object name 'a', got '%s'", decl.Name)
	common.AssertFalse(t, decl.IsTypeObject, "expected IsTypeObject to be false")
	common.AssertEqual(
		t,
		len(decl.Properties),
		1,
		"expected 1 property, got %d",
		len(decl.Properties),
	)
	if len(decl.Properties) < 1 {
		return
	}
	common.AssertEqual(
		t,
		decl.Properties[0].Name,
		"b",
		"expected property name 'b', got '%s'",
		decl.Properties[0].Name,
	)
	castAndAssertIntLiteral(t, decl.Properties[0].Value, 1)
}

func TestParseObjectDeclaration_MultipleProperties(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("point", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("1", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("y", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("2", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Properties),
		2,
		"expected 2 properties, got %d",
		len(decl.Properties),
	)
	if len(decl.Properties) < 2 {
		return
	}
	common.AssertEqual(
		t,
		decl.Properties[0].Name,
		"x",
		"expected first property 'x', got '%s'",
		decl.Properties[0].Name,
	)
	common.AssertEqual(
		t,
		decl.Properties[1].Name,
		"y",
		"expected second property 'y', got '%s'",
		decl.Properties[1].Name,
	)
}

func TestParseObjectDeclaration_Empty(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Properties),
		0,
		"expected 0 properties, got %d",
		len(decl.Properties),
	)
}

func TestParseObjectDeclaration_TypeObject(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("x", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("0", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertTrue(t, decl.IsTypeObject, "expected IsTypeObject to be true")
	common.AssertEqual(t, decl.Name, "Point", "expected object name 'Point', got '%s'", decl.Name)
}

func TestParseObjectDeclaration_Extends(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("Dog", lexer.Identifier, lexer.IdentifierName),
		makeToken("extends", lexer.Keyword, lexer.KeywordExtends),
		makeToken("Animal", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Extends),
		1,
		"expected 1 extends entry, got %d",
		len(decl.Extends),
	)
	if len(decl.Extends) < 1 {
		return
	}
	common.AssertEqual(
		t,
		decl.Extends[0].Name,
		"Animal",
		"expected extends 'Animal', got '%s'",
		decl.Extends[0].Name,
	)
}

func TestParseObjectDeclaration_Implements(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken("implements", lexer.Keyword, lexer.KeywordImplements),
		makeToken("Shape", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Implements),
		1,
		"expected 1 implements entry, got %d",
		len(decl.Implements),
	)
	if len(decl.Implements) < 1 {
		return
	}
	castAndAssertTypeIdentifier(t, decl.Implements[0], "Shape")
}

func TestParseObjectDeclaration_ExtendsAndImplements(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("Dog", lexer.Identifier, lexer.IdentifierName),
		makeToken("extends", lexer.Keyword, lexer.KeywordExtends),
		makeToken("Animal", lexer.Identifier, lexer.IdentifierName),
		makeToken("implements", lexer.Keyword, lexer.KeywordImplements),
		makeToken("Pet", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParsed(t, parser, decl, "expected object declaration but got nil")
	common.AssertEqual(
		t,
		len(decl.Extends),
		1,
		"expected 1 extends entry, got %d",
		len(decl.Extends),
	)
	if len(decl.Extends) > 0 {
		common.AssertEqual(
			t,
			decl.Extends[0].Name,
			"Animal",
			"expected extends Animal, got %v",
			decl.Extends,
		)
	}
	common.AssertEqual(
		t,
		len(decl.Implements),
		1,
		"expected 1 implements entry, got %d",
		len(decl.Implements),
	)
	if len(decl.Implements) < 1 {
		return
	}
	castAndAssertTypeIdentifier(t, decl.Implements[0], "Pet")
}

func TestParseObjectDeclaration_MissingName(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	decl := parser.ParseObjectDeclaration()

	assertParseFailed(t, parser, decl == nil, "expected nil object declaration due to missing name")
}

func TestParseStatement_ObjectDeclaration(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("1", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	stmt := parser.ParseStatement()

	assertParsed(t, parser, stmt, "expected statement but got nil")
	decl := common.AssertCastFatal[ObjectDeclaration](
		t,
		stmt,
		"expected *ObjectDeclaration, got %T",
		stmt,
	)
	common.AssertEqual(t, decl.Name, "a", "expected object name 'a', got '%s'", decl.Name)
}

func TestParseStatement_TypeObjectDeclaration(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("type", lexer.Keyword, lexer.KeywordType),
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("Point", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
	}

	parser := NewParser(tokens)
	stmt := parser.ParseStatement()

	assertParsed(t, parser, stmt, "expected statement but got nil")
	decl := common.AssertCastFatal[ObjectDeclaration](
		t,
		stmt,
		"expected *ObjectDeclaration, got %T",
		stmt,
	)
	common.AssertTrue(t, decl.IsTypeObject, "expected IsTypeObject to be true")
}

// ---------- ParseMemberExpr Tests ----------

func TestParseMemberExpr_Basic(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	expr := parser.ParseMemberExpr(false)

	assertParsed(t, parser, expr, "expected member expression but got nil")
	castAndAssertIdentifier(t, expr.Object, "a")
	common.AssertEqual(t, expr.Property, "b", "expected property 'b', got '%s'", expr.Property)
	common.AssertFalse(t, expr.IsStatement, "expected IsStatement to be false")
}

func TestParseExpression_MemberAccess(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	expr := parser.ParseExpression(true)

	assertParsed(t, parser, expr, "expected expression but got nil")
	member := castAndAssertMemberExpr(t, expr, "b")
	common.AssertTrue(t, member.IsStatement, "expected IsStatement to be true")
}

func TestParseMemberExpr_Chained(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("c", lexer.Identifier, lexer.IdentifierName),
	}

	parser := NewParser(tokens)
	expr := parser.ParseExpression(false)

	assertParsed(t, parser, expr, "expected expression but got nil")
	outer := castAndAssertMemberExpr(t, expr, "c")
	castAndAssertMemberExpr(t, outer.Object, "b")
}

func TestParseMemberExpr_MissingProperty(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
	}

	parser := NewParser(tokens)
	expr := parser.ParseMemberExpr(false)

	assertParseFailed(
		t,
		parser,
		expr == nil,
		"expected nil member expression due to missing property",
	)
}

func TestParseReturn_MemberAccess(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("return", lexer.Keyword, lexer.KeywordReturn),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	retStmt := parser.ParseReturn()

	assertParsed(t, parser, retStmt, "expected return statement but got nil")
	ret := common.AssertCastFatal[Return](t, retStmt, "expected *Return, got %T", retStmt)
	castAndAssertMemberExpr(t, ret.Value, "b")
}

func TestParseProgram_ObjectExample(t *testing.T) {
	tokens := []lexer.Token{
		makeToken("object", lexer.Keyword, lexer.KeywordObject),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken("{", lexer.Punctuator, lexer.BlockStart),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(":", lexer.Punctuator, lexer.Colon),
		makeToken("1", lexer.Constant, lexer.Int),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
		makeToken("}", lexer.Punctuator, lexer.BlockEnd),
		makeToken("return", lexer.Keyword, lexer.KeywordReturn),
		makeToken("a", lexer.Identifier, lexer.IdentifierName),
		makeToken(".", lexer.Operator, lexer.OperatorDot),
		makeToken("b", lexer.Identifier, lexer.IdentifierName),
		makeToken(";", lexer.Punctuator, lexer.StatementEnd),
	}

	parser := NewParser(tokens)
	program := parser.ParseProgram()

	assertParsed(t, parser, program, "expected program but got nil")
	common.AssertEqual(
		t,
		len(program.Statements),
		2,
		"expected 2 statements, got %d",
		len(program.Statements),
	)
	if len(program.Statements) < 2 {
		return
	}
	decl := common.AssertCastFatal[ObjectDeclaration](
		t,
		program.Statements[0],
		"expected first statement *ObjectDeclaration, got %T",
		program.Statements[0],
	)
	common.AssertEqual(t, decl.Name, "a", "expected object name 'a', got '%s'", decl.Name)
	ret := common.AssertCastFatal[Return](
		t,
		program.Statements[1],
		"expected second statement *Return, got %T",
		program.Statements[1],
	)
	castAndAssertMemberExpr(t, ret.Value, "b")
}

func TestParseProgram_ObjectExampleFromSource(t *testing.T) {
	lexResult := lexer.NewLexer().Lex("object a {\n  b: 1;\n}\n\nreturn a.b;\n")
	common.AssertEqual(t, len(lexResult.Errors), 0, "unexpected lexer errors: %v", lexResult.Errors)

	parser := NewParser(lexResult.Tokens)
	program := parser.ParseProgram()

	assertParsed(t, parser, program, "expected program but got nil")
	common.AssertEqual(
		t,
		len(program.Statements),
		2,
		"expected 2 statements, got %d",
		len(program.Statements),
	)
	if len(program.Statements) < 2 {
		return
	}
	common.AssertCastFatal[ObjectDeclaration](
		t,
		program.Statements[0],
		"expected first statement *ObjectDeclaration, got %T",
		program.Statements[0],
	)
	ret := common.AssertCastFatal[Return](
		t,
		program.Statements[1],
		"expected second statement *Return, got %T",
		program.Statements[1],
	)
	castAndAssertMemberExpr(t, ret.Value, "b")
}
