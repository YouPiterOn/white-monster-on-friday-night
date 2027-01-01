package compiler

func RegisterStdGlobals(gt *GlobalTable) {
	gt.DefineVariable(
		"println",
		false,
		TypeFunction(&FuncSignature{
			CallArgs:   []*Type{TypeArrayOf(TypeAny())},
			ReturnType: TypeVoid(),
			Vararg:     true,
		}),
	)
	gt.DefineVariable(
		"append",
		false,
		TypeFunction(&FuncSignature{
			CallArgs:   []*Type{TypeArrayOf(TypeInt()), TypeInt()},
			ReturnType: TypeArrayOf(TypeInt()),
			Vararg:     false,
		}),
	)

	gt.DefineType("Int", TypeInt())
	gt.DefineType("Float", TypeFloat())
	gt.DefineType("String", TypeString())
	gt.DefineType("Bool", TypeBool())
	gt.DefineType("null", TypeNull())
	gt.DefineType("void", TypeVoid())
}
