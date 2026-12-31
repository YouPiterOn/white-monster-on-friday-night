package compiler

import (
	"youpiteron.dev/white-monster-on-friday-night/internal/ast"
	"youpiteron.dev/white-monster-on-friday-night/internal/lexer"
)

type BinaryOpInfo struct {
	ResultType *ast.Type
	OpCode     OpCode
}

type BinaryOpDescriptor struct {
	Left     *ast.Type
	Right    *ast.Type
	Operator lexer.OperatorSubkind
}

type BinaryOpRegistry struct {
	ops map[lexer.OperatorSubkind]map[ast.TypeEnum]map[ast.TypeEnum]BinaryOpInfo
}

func NewBinaryOpRegistry() *BinaryOpRegistry {
	return &BinaryOpRegistry{
		ops: make(map[lexer.OperatorSubkind]map[ast.TypeEnum]map[ast.TypeEnum]BinaryOpInfo),
	}
}

func (r *BinaryOpRegistry) Register(descriptor BinaryOpDescriptor, info BinaryOpInfo) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		opMap = make(map[ast.TypeEnum]map[ast.TypeEnum]BinaryOpInfo)
		r.ops[descriptor.Operator] = opMap
	}
	leftMap, ok := opMap[descriptor.Left.Type]
	if !ok {
		leftMap = make(map[ast.TypeEnum]BinaryOpInfo)
		opMap[descriptor.Left.Type] = leftMap
	}
	leftMap[descriptor.Right.Type] = info
}

/*
The two side op is an op that can be applied to two sides of the expression.

Example: int + float -> float and float + int -> float
*/
func (r *BinaryOpRegistry) RegisterTwoSide(descriptor BinaryOpDescriptor, info BinaryOpInfo) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		opMap = make(map[ast.TypeEnum]map[ast.TypeEnum]BinaryOpInfo)
		r.ops[descriptor.Operator] = opMap
	}

	leftMap, ok := opMap[descriptor.Left.Type]
	if !ok {
		leftMap = make(map[ast.TypeEnum]BinaryOpInfo)
		opMap[descriptor.Left.Type] = leftMap
	}
	rightMap, ok := opMap[descriptor.Right.Type]
	if !ok {
		rightMap = make(map[ast.TypeEnum]BinaryOpInfo)
		opMap[descriptor.Right.Type] = rightMap
	}

	leftMap[descriptor.Right.Type] = info
	rightMap[descriptor.Left.Type] = info
}

func (r *BinaryOpRegistry) Resolve(descriptor BinaryOpDescriptor) (BinaryOpInfo, bool) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		return BinaryOpInfo{}, false
	}
	leftMap, ok := opMap[descriptor.Left.Type]
	if !ok {
		return BinaryOpInfo{}, false
	}
	info, ok := leftMap[descriptor.Right.Type]
	return info, ok
}
