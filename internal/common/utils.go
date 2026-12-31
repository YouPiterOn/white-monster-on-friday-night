package common

func CastOrPanic[T any](obj any, errorMessage string) *T {
	objT, ok := obj.(*T)
	if !ok {
		panic(errorMessage)
	}
	return objT
}
