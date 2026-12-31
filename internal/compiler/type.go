package compiler

type PrimitiveType int

const (
	TYPE_ANY PrimitiveType = iota
	TYPE_UNKNOWN
	TYPE_INT
	TYPE_FLOAT
	TYPE_STRING
	TYPE_BOOL
	TYPE_NULL
	TYPE_VOID
	TYPE_ARRAY
	TYPE_OBJECT
	TYPE_FUNCTION
)

func (p PrimitiveType) String() string {
	return [...]string{
		"any",
		"unknown",
		"int",
		"float",
		"string",
		"bool",
		"null",
		"void",
		"array",
		"object",
		"function",
	}[p]
}

type FuncSignature struct {
	CallArgs   []*Type
	ReturnType *Type
	Vararg     bool
}

func (self *FuncSignature) IsSubsignatureOf(other *FuncSignature) bool {
	if len(self.CallArgs) != len(other.CallArgs) {
		return false
	}
	if self.Vararg != other.Vararg {
		return false
	}
	for i := range other.CallArgs {
		if !other.CallArgs[i].IsSubtypeOf(self.CallArgs[i]) {
			return false
		}
	}
	return self.ReturnType.IsSubtypeOf(other.ReturnType)
}

type Type struct {
	PrimitiveType PrimitiveType
	Proto         *Type
	ElementType   *Type
	Properties    map[string]*Type
	FuncSignature *FuncSignature
}

func (self *Type) IsSubtypeOf(other *Type) bool {
	if self.PrimitiveType == TYPE_UNKNOWN || other.PrimitiveType == TYPE_ANY {
		return true
	}
	if other.PrimitiveType == TYPE_UNKNOWN {
		return false
	}
	if other.Proto != nil {
		if self.IsSubtypeOf(other.Proto) {
			return true
		}
	}
	if self.PrimitiveType == TYPE_FUNCTION {
		if other.PrimitiveType != TYPE_FUNCTION || self.FuncSignature == nil ||
			other.FuncSignature == nil {
			return false
		}
		return self.FuncSignature.IsSubsignatureOf(other.FuncSignature)
	}
	if self.PrimitiveType == TYPE_ARRAY {
		if other.PrimitiveType != TYPE_ARRAY {
			return false
		}
		return self.ElementType.IsSubtypeOf(other.ElementType)
	}
	if self.PrimitiveType == TYPE_OBJECT {
		if other.PrimitiveType != TYPE_OBJECT {
			return false
		}
		for key, value := range other.Properties {
			if selfValue, ok := self.Properties[key]; !ok || !selfValue.IsSubtypeOf(value) {
				return false
			}
		}
		return true
	}

	return self.PrimitiveType == other.PrimitiveType
}

func TypeInt() *Type {
	return &Type{PrimitiveType: TYPE_INT}
}

func TypeFloat() *Type {
	return &Type{PrimitiveType: TYPE_FLOAT}
}

func TypeString() *Type {
	return &Type{PrimitiveType: TYPE_STRING}
}

func TypeBool() *Type {
	return &Type{PrimitiveType: TYPE_BOOL}
}

func TypeNull() *Type {
	return &Type{PrimitiveType: TYPE_NULL}
}

func TypeVoid() *Type {
	return &Type{PrimitiveType: TYPE_VOID}
}

func TypeArrayOf(elementType *Type) *Type {
	return &Type{PrimitiveType: TYPE_ARRAY, ElementType: elementType}
}

func TypeAny() *Type {
	return &Type{PrimitiveType: TYPE_ANY}
}

func TypeUnknown() *Type {
	return &Type{PrimitiveType: TYPE_UNKNOWN}
}

func TypeObject(properties map[string]*Type, proto *Type) *Type {
	return &Type{PrimitiveType: TYPE_OBJECT, Properties: properties, Proto: proto}
}

func TypeFunction(funcSignature *FuncSignature) *Type {
	return &Type{
		PrimitiveType: TYPE_FUNCTION,
		FuncSignature: funcSignature,
	}
}
