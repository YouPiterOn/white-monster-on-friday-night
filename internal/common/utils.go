package common

import "reflect"

func CastOrPanic[T any](obj any, errorMessage string) *T {
	objT, ok := obj.(*T)
	if !ok {
		panic(errorMessage)
	}
	return objT
}

// IsNil checks if the value is nil.
func IsNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}
