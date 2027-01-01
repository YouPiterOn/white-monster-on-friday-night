package compiler

import "testing"

func TestIsSubtypeOf(t *testing.T) {
	intT := TypeInt()
	floatT := TypeFloat()
	stringT := TypeString()
	boolT := TypeBool()
	nullT := TypeNull()
	voidT := TypeVoid()
	anyT := TypeAny()
	unknownT := TypeUnknown()

	intArray := TypeArrayOf(intT)
	anyArray := TypeArrayOf(anyT)

	emptyObject := TypeObject(map[string]*Type{}, nil)
	point := TypeObject(map[string]*Type{"x": intT, "y": intT}, nil)
	pointX := TypeObject(map[string]*Type{"x": intT}, nil)
	pointYX := TypeObject(map[string]*Type{"y": intT, "x": intT}, nil)
	pointAnyX := TypeObject(map[string]*Type{"x": anyT}, nil)
	nestedWide := TypeObject(map[string]*Type{"p": point}, nil)
	nestedNarrow := TypeObject(map[string]*Type{"p": pointX}, nil)

	animal := TypeObject(map[string]*Type{"name": stringT}, nil)
	dog := TypeObject(map[string]*Type{"name": stringT, "breed": stringT}, animal)
	cat := TypeObject(map[string]*Type{"name": stringT, "indoor": boolT}, animal)
	namedPoint := TypeObject(map[string]*Type{"x": intT, "y": intT}, pointX)

	fnIntToInt := TypeFunction(
		&FuncSignature{CallArgs: []*Type{intT}, ReturnType: intT, Vararg: false},
	)
	fnAnyToInt := TypeFunction(
		&FuncSignature{CallArgs: []*Type{anyT}, ReturnType: intT, Vararg: false},
	)
	fnIntToAny := TypeFunction(
		&FuncSignature{CallArgs: []*Type{intT}, ReturnType: anyT, Vararg: false},
	)
	fnIntToString := TypeFunction(
		&FuncSignature{CallArgs: []*Type{intT}, ReturnType: stringT, Vararg: false},
	)
	fnIntIntToInt := TypeFunction(
		&FuncSignature{CallArgs: []*Type{intT, intT}, ReturnType: intT, Vararg: false},
	)
	fnIntVararg := TypeFunction(
		&FuncSignature{CallArgs: []*Type{intT}, ReturnType: intT, Vararg: true},
	)
	fnPointToPointX := TypeFunction(
		&FuncSignature{CallArgs: []*Type{point}, ReturnType: pointX, Vararg: false},
	)
	fnPointXToPoint := TypeFunction(
		&FuncSignature{CallArgs: []*Type{pointX}, ReturnType: point, Vararg: false},
	)

	cases := []struct {
		name  string
		sub   *Type
		super *Type
		want  bool
	}{
		// Reflexivity and primitive identity.
		{"int <: int", intT, intT, true},
		{"float <: float", floatT, floatT, true},
		{"string <: string", stringT, stringT, true},
		{"bool <: bool", boolT, boolT, true},
		{"null <: null", nullT, nullT, true},
		{"void <: void", voidT, voidT, true},
		{"int <: float", intT, floatT, false},
		{"float <: int", floatT, intT, false},
		{"int <: string", intT, stringT, false},
		{"null <: void", nullT, voidT, false},
		{"void <: null", voidT, nullT, false},

		// any is the top type: every type is usable as any, any is not usable as a primitive.
		{"int <: any", intT, anyT, true},
		{"string <: any", stringT, anyT, true},
		{"[]int <: any", intArray, anyT, true},
		{"object <: any", point, anyT, true},
		{"function <: any", fnIntToInt, anyT, true},
		{"any <: any", anyT, anyT, true},
		{"any <: int", anyT, intT, false},
		{"any <: string", anyT, stringT, false},
		{"any <: []int", anyT, intArray, false},
		{"any <: object", anyT, point, false},
		{"any <: function", anyT, fnIntToInt, false},

		// unknown is the bottom / error type: it can flow into any slot, other types cannot flow into unknown.
		{"unknown <: int", unknownT, intT, true},
		{"unknown <: any", unknownT, anyT, true},
		{"unknown <: unknown", unknownT, unknownT, true},
		{"unknown <: object", unknownT, point, true},
		{"int <: unknown", intT, unknownT, false},
		{"any <: unknown", anyT, unknownT, false},

		// Arrays are covariant products of one field, as in an immutable ADT list.
		{"[]int <: []int", intArray, intArray, true},
		{"[]int <: []any", intArray, anyArray, true},
		{"[]any <: []int", anyArray, intArray, false},
		{"[]int <: []string", intArray, TypeArrayOf(stringT), false},
		{
			"[][]int <: [][]any",
			TypeArrayOf(intArray),
			TypeArrayOf(anyArray),
			true,
		},
		{"[]int <: int", intArray, intT, false},
		{"int <: []int", intT, intArray, false},
		{"[]int <: object", intArray, point, false},

		// Objects are products: extra fields are allowed, missing fields are not, field order does not matter.
		{"{x,y} <: {x,y}", point, point, true},
		{"{x,y} <: {x}", point, pointX, true},
		{"{x} <: {x,y}", pointX, point, false},
		{"{y,x} <: {x,y}", pointYX, point, true},
		{"{x:int} <: {x:any}", pointX, pointAnyX, true},
		{"{x:any} <: {x:int}", pointAnyX, pointX, false},
		{"{p:{x,y}} <: {p:{x}}", nestedWide, nestedNarrow, true},
		{"{p:{x}} <: {p:{x,y}}", nestedNarrow, nestedWide, false},
		{"{} <: {x}", emptyObject, pointX, false},
		{"{x} <: {}", pointX, emptyObject, true},
		{"object <: int", point, intT, false},
		{"int <: object", intT, point, false},

		// Functions: parameters are contravariant, returns are covariant.
		{"(int)->int <: (int)->int", fnIntToInt, fnIntToInt, true},
		{"(any)->int <: (int)->int", fnAnyToInt, fnIntToInt, true},
		{"(int)->int <: (any)->int", fnIntToInt, fnAnyToInt, false},
		{"(int)->int <: (int)->any", fnIntToInt, fnIntToAny, true},
		{"(int)->any <: (int)->int", fnIntToAny, fnIntToInt, false},
		{"(int)->int <: (int)->string", fnIntToInt, fnIntToString, false},
		{"({x})->{x,y} <: ({x,y})->{x}", fnPointXToPoint, fnPointToPointX, true},
		{"({x,y})->{x} <: ({x})->{x,y}", fnPointToPointX, fnPointXToPoint, false},
		{"(int)->int <: (int,int)->int", fnIntToInt, fnIntIntToInt, false},
		{"(int)->int <: (int...)->int", fnIntToInt, fnIntVararg, false},
		{"function <: int", fnIntToInt, intT, false},
		{"int <: function", intT, fnIntToInt, false},

		// Proto is nominal inheritance: a named type is usable as its proto, and still has to satisfy the proto's fields.
		{"dog <: animal", dog, animal, true},
		{"animal <: dog", animal, dog, false},
		{"dog <: cat", dog, cat, false},
		{"named {x,y} <: proto {x}", namedPoint, pointX, true},
		{"named {x,y} <: {x,y}", namedPoint, point, true},
		{"dog <: any", dog, anyT, true},
		{"unknown <: dog", unknownT, dog, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.sub.IsSubtypeOf(c.super)
			if got != c.want {
				t.Errorf("IsSubtypeOf() = %v, want %v", got, c.want)
			}
		})
	}
}

func TestIsSubsignatureOf(t *testing.T) {
	intT := TypeInt()
	anyT := TypeAny()
	stringT := TypeString()
	point := TypeObject(map[string]*Type{"x": intT, "y": intT}, nil)
	pointX := TypeObject(map[string]*Type{"x": intT}, nil)

	sig := func(args []*Type, ret *Type, vararg bool) *FuncSignature {
		return &FuncSignature{CallArgs: args, ReturnType: ret, Vararg: vararg}
	}

	intToInt := sig([]*Type{intT}, intT, false)
	anyToInt := sig([]*Type{anyT}, intT, false)
	intToAny := sig([]*Type{intT}, anyT, false)
	intToString := sig([]*Type{intT}, stringT, false)
	intIntToInt := sig([]*Type{intT, intT}, intT, false)
	intVararg := sig([]*Type{intT}, intT, true)
	pointToPointX := sig([]*Type{point}, pointX, false)
	pointXToPoint := sig([]*Type{pointX}, point, false)
	noArgsToInt := sig([]*Type{}, intT, false)

	cases := []struct {
		name  string
		sub   *FuncSignature
		super *FuncSignature
		want  bool
	}{
		{"same signature", intToInt, intToInt, true},
		{"wider param is a subsignature", anyToInt, intToInt, true},
		{"narrower param is not a subsignature", intToInt, anyToInt, false},
		{"narrower return is a subsignature", intToInt, intToAny, true},
		{"wider return is not a subsignature", intToAny, intToInt, false},
		{"unrelated return", intToInt, intToString, false},
		{"contravariant param and covariant return", pointXToPoint, pointToPointX, true},
		{"reversed object function", pointToPointX, pointXToPoint, false},
		{"arity mismatch", intToInt, intIntToInt, false},
		{"vararg mismatch", intToInt, intVararg, false},
		{"no args <: no args", noArgsToInt, noArgsToInt, true},
		{"no args vs one arg", noArgsToInt, intToInt, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.sub.IsSubsignatureOf(c.super)
			if got != c.want {
				t.Errorf("IsSubsignatureOf() = %v, want %v", got, c.want)
			}
		})
	}
}
