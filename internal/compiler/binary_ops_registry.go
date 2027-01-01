package compiler

import (
	"youpiteron.dev/white-monster-on-friday-night/internal/lexer"
)

type BinaryOpInfo struct {
	ResultType *Type
	OpCode     OpCode
}

type BinaryOpDescriptor struct {
	Left     *Type
	Right    *Type
	Operator lexer.OperatorSubkind
}

type BinaryOpRegistry struct {
	ops map[lexer.OperatorSubkind]map[*Type]map[*Type]BinaryOpInfo
}

func NewBinaryOpRegistry() *BinaryOpRegistry {
	return &BinaryOpRegistry{
		ops: make(map[lexer.OperatorSubkind]map[*Type]map[*Type]BinaryOpInfo),
	}
}

func (r *BinaryOpRegistry) Register(descriptor BinaryOpDescriptor, info BinaryOpInfo) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		opMap = make(map[*Type]map[*Type]BinaryOpInfo)
		r.ops[descriptor.Operator] = opMap
	}
	leftMap, ok := opMap[descriptor.Left]
	if !ok {
		leftMap = make(map[*Type]BinaryOpInfo)
		opMap[descriptor.Left] = leftMap
	}
	leftMap[descriptor.Right] = info
}

/*
The two side op is an op that can be applied to two sides of the expression.

Example: int + float -> float and float + int -> float
*/
func (r *BinaryOpRegistry) RegisterTwoSide(descriptor BinaryOpDescriptor, info BinaryOpInfo) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		opMap = make(map[*Type]map[*Type]BinaryOpInfo)
		r.ops[descriptor.Operator] = opMap
	}

	leftMap, ok := opMap[descriptor.Left]
	if !ok {
		leftMap = make(map[*Type]BinaryOpInfo)
		opMap[descriptor.Left] = leftMap
	}
	rightMap, ok := opMap[descriptor.Right]
	if !ok {
		rightMap = make(map[*Type]BinaryOpInfo)
		opMap[descriptor.Right] = rightMap
	}

	leftMap[descriptor.Right] = info
	rightMap[descriptor.Left] = info
}

func (r *BinaryOpRegistry) Resolve(descriptor BinaryOpDescriptor) (BinaryOpInfo, bool) {
	opMap, ok := r.ops[descriptor.Operator]
	if !ok {
		return BinaryOpInfo{}, false
	}
	leftMap, ok := opMap[descriptor.Left]
	if !ok {
		return BinaryOpInfo{}, false
	}
	info, ok := leftMap[descriptor.Right]
	return info, ok
}
