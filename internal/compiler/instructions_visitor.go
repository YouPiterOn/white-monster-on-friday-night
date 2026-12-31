package compiler

import (
	"fmt"

	"youpiteron.dev/white-monster-on-friday-night/internal/ast"
	"youpiteron.dev/white-monster-on-friday-night/internal/common"
)

type VisitExprResult struct {
	Reg    int
	TypeOf *Type
}

func CastVisitExprResult(result any) (*VisitExprResult, bool) {
	if result == nil {
		return nil, false
	}
	return common.CastOrPanic[VisitExprResult](
		result,
		fmt.Sprintf("COMPILER ERROR: result %v is not a VisitExprResult", result),
	), true
}

type VisitTypeExprResult struct {
	TypeOf *Type
}

func CastVisitTypeExprResult(result any) (*VisitTypeExprResult, bool) {
	if result == nil {
		return nil, false
	}
	return common.CastOrPanic[VisitTypeExprResult](
		result,
		fmt.Sprintf("COMPILER ERROR: result %v is not a VisitTypeExprResult", result),
	), true
}

type InstructionsVisitor struct {
	context        Context
	globalTable    *GlobalTable
	errors         []common.Error
	warnings       []common.Error
	reg            int
	functionProtos []FunctionProto
	moduleProtos   []ModuleProto
}

// ---------- Constructor ----------

func NewInstructionsVisitor() *InstructionsVisitor {
	globalTable := NewGlobalTable()
	RegisterStdGlobals(globalTable)
	return &InstructionsVisitor{
		context:        nil,
		globalTable:    globalTable,
		errors:         []common.Error{},
		warnings:       []common.Error{},
		reg:            0,
		functionProtos: []FunctionProto{},
	}
}

// ---------- Helpers ----------

func (v *InstructionsVisitor) EnterModuleContext() {
	v.context = NewModuleContext()
}

func (v *InstructionsVisitor) ExitModuleContext() {
	moduleContext := CastModuleContext(v.context)
	moduleProto := BuildModuleProto(*moduleContext, v.functionProtos)
	v.moduleProtos = append(v.moduleProtos, *moduleProto)
	v.context = nil
	v.functionProtos = []FunctionProto{}
}

func (v *InstructionsVisitor) EmitModuleProto() *ModuleProto {
	moduleContext := CastModuleContext(v.context)
	moduleProto := BuildModuleProto(*moduleContext, v.functionProtos)
	moduleContext.ClearInstructions()
	return moduleProto
}

func (v *InstructionsVisitor) addError(message string, pos *common.SourcePos) {
	v.errors = append(v.errors, common.Error{Message: message, Pos: pos})
}

func (v *InstructionsVisitor) addWarning(message string, pos *common.SourcePos) {
	v.warnings = append(v.warnings, common.Error{Message: message, Pos: pos})
}

func (v *InstructionsVisitor) nextReg() int {
	reg := v.reg
	v.reg++
	return reg
}

func (v *InstructionsVisitor) resetReg() int {
	reg := v.reg
	v.reg = 0
	return reg
}

func (v *InstructionsVisitor) enterFunctionContext(returnType *Type) {
	v.context = NewFunctionContext(v.context, returnType)
}

func (v *InstructionsVisitor) exitFunctionContext() int {
	functionProto := BuildFunctionProto(v.context)
	v.functionProtos = append(v.functionProtos, *functionProto)
	v.context = v.context.Parent()
	return len(v.functionProtos) - 1
}

func (v *InstructionsVisitor) enterBlockContext() {
	v.context = NewBlockContext(v.context)
}

func (v *InstructionsVisitor) exitBlockContext() {
	v.context = v.context.Parent()
}

// ---------- Visitor Implementations ----------

func (v *InstructionsVisitor) VisitProgram(n *ast.Program) any {
	for _, statement := range n.Statements {
		statement.Visit(v)
		v.resetReg()
	}
	return nil
}

func (v *InstructionsVisitor) VisitDeclaration(n *ast.Declaration) any {
	_, ok := v.context.FindLocalVariable(n.Identifier.Name)
	if ok {
		v.addError(
			fmt.Sprintf("variable %s already defined", n.Identifier.Name),
			n.Identifier.Pos(),
		)
		return nil
	}

	var declarationType *VisitTypeExprResult
	if n.IsTyped {
		rawDeclarationType := n.TypeOf.Visit(v)
		declarationType, ok = CastVisitTypeExprResult(rawDeclarationType)
		if !ok {
			return nil
		}
	}

	// Declaration with a defined value
	if n.Value != nil {
		rawDeclarationValue := n.Value.Visit(v)
		declarationValue, ok := CastVisitExprResult(rawDeclarationValue)
		if !ok {
			return nil
		}

		if n.IsTyped {
			if !declarationValue.TypeOf.IsSubtypeOf(declarationType.TypeOf) {
				v.addError(
					fmt.Sprintf(
						"variable %s is of type %s, but declaration is of type %s",
						n.Identifier.Name,
						declarationValue.TypeOf,
						declarationType.TypeOf,
					),
					n.Identifier.Pos(),
				)
				return nil
			}
		}

		slot := v.context.DefineVariable(n.Identifier.Name, n.IsMutable, declarationValue.TypeOf)

		v.context.AddInstruction(InstrStoreVar(declarationValue.Reg, slot))
		return nil
	}

	// Declaration with a default value
	if !n.IsTyped {
		v.addError(
			fmt.Sprintf(
				"type is required for declaration of variable %s with default value",
				n.Identifier.Name,
			),
			n.Identifier.Pos(),
		)
		return nil
	}
	if !n.IsMutable {
		v.addError(
			fmt.Sprintf("constant %s must have a value", n.Identifier.Name),
			n.Identifier.Pos(),
		)
		return nil
	}
	defaultValue := DefaultValue(declarationType.TypeOf)
	constIndex := v.context.AddConstant(defaultValue)
	slot := v.context.DefineVariable(n.Identifier.Name, n.IsMutable, declarationType.TypeOf)

	reg := v.nextReg()
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	v.context.AddInstruction(InstrStoreVar(reg, slot))

	return nil
}

func (v *InstructionsVisitor) VisitAssignment(n *ast.Assignment) any {
	var globalVar *Variable
	localVar, upvar, ok := v.context.FindVariable(n.Identifier.Name)
	if !ok {
		globalVar, ok = v.globalTable.FindVariable(n.Identifier.Name)
		if !ok {
			v.addError(fmt.Sprintf("variable %s not found", n.Identifier.Name), n.Identifier.Pos())
			return nil
		}
	}
	rawAssignmentValue := n.Value.Visit(v)
	assignmentValue, ok := CastVisitExprResult(rawAssignmentValue)
	if !ok {
		return nil
	}

	// Assignment to a local variable
	if localVar != nil {
		if !localVar.Mutable {
			v.addError(
				fmt.Sprintf("variable %s is not mutable", n.Identifier.Name),
				n.Identifier.Pos(),
			)
			return nil
		}
		if !assignmentValue.TypeOf.IsSubtypeOf(localVar.TypeOf) {
			v.addError(
				fmt.Sprintf(
					"variable %s is of type %s, but assignment is of type %s",
					n.Identifier.Name,
					localVar.TypeOf,
					assignmentValue.TypeOf,
				),
				n.Identifier.Pos(),
			)
			return nil
		}
		v.context.AddInstruction(InstrStoreVar(assignmentValue.Reg, localVar.Slot))

		// Assignment to an upvar
	} else if upvar != nil {
		if !upvar.Mutable {
			v.addError(
				fmt.Sprintf("variable %s is not mutable", n.Identifier.Name),
				n.Identifier.Pos(),
			)
			return nil
		}
		if !assignmentValue.TypeOf.IsSubtypeOf(upvar.TypeOf) {
			v.addError(
				fmt.Sprintf(
					"variable %s is of type %s, but assignment is of type %s",
					n.Identifier.Name,
					upvar.TypeOf,
					assignmentValue.TypeOf,
				),
				n.Identifier.Pos(),
			)
			return nil
		}
		v.context.AddInstruction(InstrAssignUpvar(assignmentValue.Reg, upvar.LocalSlot))

		// Assignment to a global variable
	} else if globalVar != nil {
		if !globalVar.Mutable {
			v.addError(
				fmt.Sprintf("variable %s is not mutable", n.Identifier.Name),
				n.Identifier.Pos(),
			)
			return nil
		}
		if !assignmentValue.TypeOf.IsSubtypeOf(globalVar.TypeOf) {
			v.addError(
				fmt.Sprintf(
					"variable %s is of type %s, but assignment is of type %s",
					n.Identifier.Name,
					globalVar.TypeOf,
					assignmentValue.TypeOf,
				),
				n.Identifier.Pos(),
			)
			return nil
		}

		v.context.AddInstruction(InstrAssignGlobal(assignmentValue.Reg, globalVar.Slot))
	}

	return nil
}

func (v *InstructionsVisitor) VisitReturn(n *ast.Return) any {
	result := n.Value.Visit(v)
	resultVisitExpr, ok := CastVisitExprResult(result)
	if !ok {
		return nil
	}
	returnType := v.context.ReturnType()
	if !resultVisitExpr.TypeOf.IsSubtypeOf(returnType) {
		v.addError(
			fmt.Sprintf(
				"return value must be of type %s, but got %s",
				returnType,
				resultVisitExpr.TypeOf,
			),
			n.Value.Pos(),
		)
		return nil
	}
	v.context.AddInstruction(InstrReturn(resultVisitExpr.Reg))
	return nil
}

func (v *InstructionsVisitor) VisitIntLiteral(n *ast.IntLiteral) any {
	if n.IsStatement {
		return nil
	}
	reg := v.nextReg()
	constIndex := v.context.AddConstant(NewIntValue(n.Value))
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	return &VisitExprResult{Reg: reg, TypeOf: TypeInt()}
}

func (v *InstructionsVisitor) VisitFloatLiteral(n *ast.FloatLiteral) any {
	if n.IsStatement {
		return nil
	}
	reg := v.nextReg()
	constIndex := v.context.AddConstant(NewFloatValue(n.Value))
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	return &VisitExprResult{Reg: reg, TypeOf: TypeFloat()}
}

func (v *InstructionsVisitor) VisitStringLiteral(n *ast.StringLiteral) any {
	if n.IsStatement {
		return nil
	}
	reg := v.nextReg()
	constIndex := v.context.AddConstant(NewStringValue(n.Value))
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	return &VisitExprResult{Reg: reg, TypeOf: TypeString()}
}

func (v *InstructionsVisitor) VisitBoolLiteral(n *ast.BoolLiteral) any {
	if n.IsStatement {
		return nil
	}
	reg := v.nextReg()
	constIndex := v.context.AddConstant(NewBoolValue(n.Value))
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	return &VisitExprResult{Reg: reg, TypeOf: TypeBool()}
}

func (v *InstructionsVisitor) VisitNullLiteral(n *ast.NullLiteral) any {
	if n.IsStatement {
		return nil
	}
	reg := v.nextReg()
	constIndex := v.context.AddConstant(NewNullValue())
	v.context.AddInstruction(InstrLoadConst(reg, constIndex))
	return &VisitExprResult{Reg: reg, TypeOf: TypeNull()}
}

func (v *InstructionsVisitor) VisitArrayLiteral(n *ast.ArrayLiteral) any {
	if n.IsStatement {
		return nil
	}
	elements := []int{}
	var typeOf *Type
	for _, element := range n.Elements {
		elementResult := element.Visit(v)
		elementVisitExpr, ok := CastVisitExprResult(elementResult)
		if !ok {
			return nil
		}
		elements = append(elements, elementVisitExpr.Reg)
		if typeOf == nil {
			typeOf = elementVisitExpr.TypeOf
		} else if !typeOf.IsSubtypeOf(elementVisitExpr.TypeOf) {
			v.addError(
				fmt.Sprintf(
					"array elements must be of type %s, but got %s",
					typeOf,
					elementVisitExpr.TypeOf,
				),
				element.Pos(),
			)
			return nil
		}
	}
	reg := v.nextReg()
	v.context.AddInstruction(InstrMakeArray(reg, elements))
	return &VisitExprResult{Reg: reg, TypeOf: TypeArrayOf(typeOf)}
}

func (v *InstructionsVisitor) VisitIdentifier(n *ast.Identifier) any {
	if n.IsStatement {
		return nil
	}
	var globalVar *Variable
	localVar, upvar, ok := v.context.FindVariable(n.Name)
	if !ok {
		globalVar, ok = v.globalTable.FindVariable(n.Name)
		if !ok {
			v.addError(fmt.Sprintf("variable %s not found", n.Name), n.Pos())
			return nil
		}
	}
	reg := v.nextReg()
	var typeOf *Type
	if localVar != nil {
		v.context.AddInstruction(InstrLoadVar(reg, localVar.Slot))
		typeOf = localVar.TypeOf
	} else if upvar != nil {
		v.context.AddInstruction(InstrLoadUpvar(reg, upvar.LocalSlot))
		typeOf = upvar.TypeOf
	} else if globalVar != nil {
		v.context.AddInstruction(InstrLoadGlobal(reg, globalVar.Slot))
		typeOf = globalVar.TypeOf
	}
	return &VisitExprResult{Reg: reg, TypeOf: typeOf}
}

func (v *InstructionsVisitor) VisitBinaryExpr(n *ast.BinaryExpr) any {
	leftResult := n.Left.Visit(v)
	leftVisitExpr, leftOk := CastVisitExprResult(leftResult)
	rightResult := n.Right.Visit(v)
	rightVisitExpr, rightOk := CastVisitExprResult(rightResult)

	if !leftOk || !rightOk || n.IsStatement {
		return nil
	}

	opInfo, ok := ResolveBinaryOp(n.Operator, leftVisitExpr.TypeOf, rightVisitExpr.TypeOf)
	if !ok {
		v.addError(
			fmt.Sprintf(
				"binary operator %s is not supported for types %s and %s",
				n.Operator,
				leftVisitExpr.TypeOf,
				rightVisitExpr.TypeOf,
			),
			n.Pos(),
		)
		return nil
	}
	reg := v.nextReg()
	v.context.AddInstruction(InstrBinary(opInfo.OpCode, reg, leftVisitExpr.Reg, rightVisitExpr.Reg))
	return &VisitExprResult{Reg: reg, TypeOf: opInfo.ResultType}
}

func (v *InstructionsVisitor) VisitParam(n *ast.Param) any {
	rawParamType := n.TypeOf.Visit(v)
	paramType, ok := CastVisitTypeExprResult(rawParamType)
	if !ok {
		return nil
	}

	typeOf := paramType.TypeOf
	if n.Vararg {
		typeOf = TypeArrayOf(paramType.TypeOf)
	}
	v.context.AddParam(typeOf)
	v.context.DefineVariable(n.Name, false, typeOf)
	return nil
}

func (v *InstructionsVisitor) VisitFunction(n *ast.Function) any {
	_, ok := v.context.FindLocalVariable(n.Name)
	if ok {
		v.addError(fmt.Sprintf("variable %s already defined", n.Name), n.Pos())
		return nil
	}

	params := make([]*Type, len(n.Params))

	for i, param := range n.Params {
		rawParamType := param.TypeOf.Visit(v)
		paramType, ok := CastVisitTypeExprResult(rawParamType)
		if !ok {
			return nil
		}
		params[i] = paramType.TypeOf
	}

	rawReturnType := n.ReturnType.Visit(v)
	returnType, ok := CastVisitTypeExprResult(rawReturnType)
	if !ok {
		return nil
	}

	typeOf := TypeFunction(&FuncSignature{
		CallArgs:   params,
		ReturnType: returnType.TypeOf,
		Vararg:     n.Vararg,
	})
	slot := v.context.DefineVariable(n.Name, false, typeOf)

	v.enterFunctionContext(returnType.TypeOf)

	for _, param := range n.Params {
		param.Visit(v)
	}

	for _, statement := range n.Body {
		statement.Visit(v)
	}

	functionSlot := v.exitFunctionContext()

	reg := v.nextReg()
	v.context.AddInstruction(InstrClosure(reg, functionSlot))
	v.context.AddInstruction(InstrStoreVar(reg, slot))
	return &VisitExprResult{Reg: reg, TypeOf: typeOf}
}

func (v *InstructionsVisitor) VisitBlock(n *ast.Block) any {
	v.enterBlockContext()
	for _, statement := range n.Statements {
		statement.Visit(v)
	}
	v.exitBlockContext()
	return nil
}

func (v *InstructionsVisitor) VisitCallExpr(n *ast.CallExpr) any {
	result := n.Identifier.Visit(v)
	resultVisitExpr, ok := CastVisitExprResult(result)
	if !ok {
		return nil
	}

	typeOf := resultVisitExpr.TypeOf
	if typeOf.FuncSignature == nil {
		v.addError(
			fmt.Sprintf("variable %s is not callable", n.Identifier.Name),
			n.Identifier.Pos(),
		)
		return nil
	}

	if len(n.Arguments) < len(typeOf.FuncSignature.CallArgs) {
		v.addError(
			fmt.Sprintf(
				"function %s takes %d arguments, but got %d",
				n.Identifier.Name,
				len(typeOf.FuncSignature.CallArgs),
				len(n.Arguments),
			),
			n.Identifier.Pos(),
		)
		return nil
	} else if len(n.Arguments) > len(typeOf.FuncSignature.CallArgs) && !typeOf.FuncSignature.Vararg {
		v.addError(
			fmt.Sprintf(
				"function %s takes %d arguments, but got %d",
				n.Identifier.Name,
				len(typeOf.FuncSignature.CallArgs),
				len(n.Arguments),
			),
			n.Identifier.Pos(),
		)
		return nil
	}

	args := []int{}
	isOk := true

	if typeOf.FuncSignature.Vararg {
		args, isOk = v.handleArgsWithVararg(n.Arguments, typeOf.FuncSignature.CallArgs)
	} else {
		args, isOk = v.handleArgsWithoutVararg(n.Arguments, typeOf.FuncSignature.CallArgs)
	}

	if !isOk {
		return nil
	}

	resultReg := v.nextReg()
	v.context.AddInstruction(InstrCall(resultReg, resultVisitExpr.Reg, args))
	return &VisitExprResult{Reg: resultReg, TypeOf: typeOf.FuncSignature.ReturnType}
}

func (v *InstructionsVisitor) VisitIndexExpr(n *ast.IndexExpr) any {
	arrayResult := n.Array.Visit(v)
	arrayVisitExpr, ok := CastVisitExprResult(arrayResult)
	if !ok {
		return nil
	}
	indexResult := n.Index.Visit(v)
	indexVisitExpr, ok := CastVisitExprResult(indexResult)
	if !ok {
		return nil
	}

	if arrayVisitExpr.TypeOf.PrimitiveType != TYPE_ARRAY {
		v.addError(
			fmt.Sprintf("expression must be of type array, but got %s", arrayVisitExpr.TypeOf),
			n.Array.Pos(),
		)
		return nil
	}
	if indexVisitExpr.TypeOf.PrimitiveType != TYPE_INT {
		v.addError(
			fmt.Sprintf("index must be of type int, but got %s", indexVisitExpr.TypeOf),
			n.Index.Pos(),
		)
		return nil
	}
	reg := v.nextReg()
	v.context.AddInstruction(InstrIndexArray(reg, arrayVisitExpr.Reg, indexVisitExpr.Reg))
	return &VisitExprResult{Reg: reg, TypeOf: arrayVisitExpr.TypeOf.ElementType}
}

func (v *InstructionsVisitor) VisitMemberExpr(n *ast.MemberExpr) any {
	objectResult := n.Object.Visit(v)
	_, ok := CastVisitExprResult(objectResult)
	if !ok {
		return nil
	}
	return nil
}

func (v *InstructionsVisitor) VisitIf(n *ast.If) any {
	conditionResult := n.Condition.Visit(v)
	conditionVisitExpr, ok := CastVisitExprResult(conditionResult)
	if !ok {
		return nil
	}
	if conditionVisitExpr.TypeOf.PrimitiveType != TYPE_BOOL {
		v.addError(
			fmt.Sprintf("condition must be of type bool, but got %s", conditionVisitExpr.TypeOf),
			n.Condition.Pos(),
		)
		return nil
	}
	reg := conditionVisitExpr.Reg
	jumpIfFalseIndex := v.context.AddInstruction(InstrJumpIfFalse(reg, -1))

	for _, statement := range n.Body {
		statement.Visit(v)
	}
	elseBodyIndex := -1
	if len(n.ElseBody) > 0 {
		elseBodyIndex = v.context.AddInstruction(InstrJump(-1))
	}
	endIfTarget := v.context.InstructionsLength() - 1
	v.context.SetInstruction(jumpIfFalseIndex, InstrJumpIfFalse(reg, endIfTarget))

	for _, statement := range n.ElseBody {
		statement.Visit(v)
	}

	if elseBodyIndex != -1 {
		endElseTarget := v.context.InstructionsLength() - 1
		v.context.SetInstruction(elseBodyIndex, InstrJump(endElseTarget))
	}
	return nil
}

func (v *InstructionsVisitor) VisitObjectDeclaration(n *ast.ObjectDeclaration) any {
	panic("not implemented")
}

func (v *InstructionsVisitor) VisitTypeDeclaration(n *ast.TypeDeclaration) any {
	panic("not implemented")
}

func (v *InstructionsVisitor) VisitTypeProperty(n *ast.TypeProperty) any {
	panic("not implemented")
}

func (v *InstructionsVisitor) VisitTypeIdentifier(n *ast.TypeIdentifier) any {
	panic("not implemented")
}

func (v *InstructionsVisitor) handleArgsWithoutVararg(
	arguments []ast.Expression,
	callArgs []*Type,
) ([]int, bool) {
	args := []int{}
	isOk := true

	for i, argument := range arguments {
		paramType := callArgs[i]

		argumentResult := argument.Visit(v)
		argumentVisitExpr, ok := CastVisitExprResult(argumentResult)
		if !ok {
			return nil, false
		}

		if !typecheck(argumentVisitExpr.TypeOf, paramType) {
			v.addError(
				fmt.Sprintf(
					"argument %d must be of type %s, but got %s",
					i,
					paramType,
					argumentVisitExpr.TypeOf,
				),
				argument.Pos(),
			)
			isOk = false
			continue
		}
		args = append(args, argumentVisitExpr.Reg)
	}

	return args, isOk
}

func (v *InstructionsVisitor) handleArgsWithVararg(
	arguments []ast.Expression,
	callArgs []*Type,
) ([]int, bool) {
	args := []int{}
	isOk := true

	for i, argument := range arguments {
		if i >= len(callArgs)-1 {
			break
		}
		paramType := callArgs[i]

		argumentResult := argument.Visit(v)
		argumentVisitExpr, ok := CastVisitExprResult(argumentResult)
		if !ok {
			return nil, false
		}

		if !typecheck(argumentVisitExpr.TypeOf, paramType) {
			v.addError(
				fmt.Sprintf(
					"argument %d must be of type %s, but got %s",
					i,
					paramType,
					argumentVisitExpr.TypeOf,
				),
				argument.Pos(),
			)
			isOk = false
			continue
		}
		args = append(args, argumentVisitExpr.Reg)
	}

	firstVarargIndex := len(callArgs) - 1
	firstVararg := arguments[firstVarargIndex].Visit(v)
	firstVarargVisitExpr, ok := CastVisitExprResult(firstVararg)
	if !ok {
		return nil, false
	}

	if typecheck(firstVarargVisitExpr.TypeOf, callArgs[firstVarargIndex]) {
		if len(callArgs)-1 > firstVarargIndex {
			v.addError(
				fmt.Sprintf(
					"can't pass more arguments after array argument at %d",
					firstVarargIndex,
				),
				arguments[firstVarargIndex+1].Pos(),
			)
		}
		args = append(args, firstVarargVisitExpr.Reg)
	} else {
		varargRegs := []int{}
		paramType := callArgs[len(callArgs)-1].ElementType

		if !typecheck(firstVarargVisitExpr.TypeOf, paramType) {
			v.addError(
				fmt.Sprintf(
					"argument %d must be of type %s, but got %s",
					firstVarargIndex,
					paramType,
					firstVarargVisitExpr.TypeOf,
				),
				arguments[firstVarargIndex].Pos(),
			)
			isOk = false
		}
		varargRegs = append(varargRegs, firstVarargVisitExpr.Reg)

		for i := len(callArgs); i < len(arguments); i++ {
			argument := arguments[i]
			argumentResult := argument.Visit(v)
			argumentVisitExpr, ok := CastVisitExprResult(argumentResult)
			if !ok {
				return nil, false
			}
			if !typecheck(argumentVisitExpr.TypeOf, paramType) {
				v.addError(
					fmt.Sprintf(
						"argument %d must be of type %s, but got %s",
						i,
						paramType,
						argumentVisitExpr.TypeOf,
					),
					argument.Pos(),
				)
				isOk = false
				continue
			}
			varargRegs = append(varargRegs, argumentVisitExpr.Reg)
		}

		reg := v.nextReg()
		v.context.AddInstruction(InstrMakeArray(reg, varargRegs))

		args = append(args, reg)
	}

	return args, isOk
}

func typecheck(actual *Type, expected ...*Type) bool {
	for _, expectedType := range expected {
		if actual.IsSubtypeOf(expectedType) {
			return true
		}
	}
	return false
}
