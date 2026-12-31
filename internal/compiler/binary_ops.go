package compiler

import (
	"youpiteron.dev/white-monster-on-friday-night/internal/ast"
	"youpiteron.dev/white-monster-on-friday-night/internal/lexer"
)

func newStdBinaryOpRegistry() *BinaryOpRegistry {
	r := NewBinaryOpRegistry()

	intType := ast.TypeInt()
	floatType := ast.TypeFloat()
	stringType := ast.TypeString()
	boolType := ast.TypeBool()

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorPlus},
		BinaryOpInfo{ResultType: intType, OpCode: ADD_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorPlus},
		BinaryOpInfo{ResultType: floatType, OpCode: ADD_FLOAT},
	)
	r.Register(
		BinaryOpDescriptor{Left: stringType, Right: stringType, Operator: lexer.OperatorPlus},
		BinaryOpInfo{ResultType: stringType, OpCode: ADD_STRING},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorMinus},
		BinaryOpInfo{ResultType: intType, OpCode: SUB_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorMinus},
		BinaryOpInfo{ResultType: floatType, OpCode: SUB_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorStar},
		BinaryOpInfo{ResultType: intType, OpCode: MUL_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorStar},
		BinaryOpInfo{ResultType: floatType, OpCode: MUL_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorSlash},
		BinaryOpInfo{ResultType: intType, OpCode: DIV_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorSlash},
		BinaryOpInfo{ResultType: floatType, OpCode: DIV_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: EQ_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: boolType, Right: boolType, Operator: lexer.OperatorEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: EQ_BOOL},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: EQ_FLOAT},
	)
	r.Register(
		BinaryOpDescriptor{Left: stringType, Right: stringType, Operator: lexer.OperatorEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: EQ_STRING},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorNotEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: NE_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: boolType, Right: boolType, Operator: lexer.OperatorNotEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: NE_BOOL},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorNotEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: NE_FLOAT},
	)
	r.Register(
		BinaryOpDescriptor{Left: stringType, Right: stringType, Operator: lexer.OperatorNotEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: NE_STRING},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorGreater},
		BinaryOpInfo{ResultType: boolType, OpCode: GT_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorGreater},
		BinaryOpInfo{ResultType: boolType, OpCode: GT_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorGreaterEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: GTE_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorGreaterEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: GTE_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorLess},
		BinaryOpInfo{ResultType: boolType, OpCode: LT_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorLess},
		BinaryOpInfo{ResultType: boolType, OpCode: LT_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: intType, Right: intType, Operator: lexer.OperatorLessEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: LTE_INT},
	)
	r.Register(
		BinaryOpDescriptor{Left: floatType, Right: floatType, Operator: lexer.OperatorLessEqual},
		BinaryOpInfo{ResultType: boolType, OpCode: LTE_FLOAT},
	)

	r.Register(
		BinaryOpDescriptor{Left: boolType, Right: boolType, Operator: lexer.OperatorAnd},
		BinaryOpInfo{ResultType: boolType, OpCode: AND_BOOL},
	)
	r.Register(
		BinaryOpDescriptor{Left: boolType, Right: boolType, Operator: lexer.OperatorOr},
		BinaryOpInfo{ResultType: boolType, OpCode: OR_BOOL},
	)

	return r
}

var binaryOpRegistry = newStdBinaryOpRegistry()

func ResolveBinaryOp(
	op lexer.OperatorSubkind,
	left *ast.Type,
	right *ast.Type,
) (BinaryOpInfo, bool) {
	return binaryOpRegistry.Resolve(BinaryOpDescriptor{Left: left, Right: right, Operator: op})
}
