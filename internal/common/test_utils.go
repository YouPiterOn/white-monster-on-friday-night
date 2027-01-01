package common

import (
	"reflect"
	"testing"
)

func isNil(value any) bool {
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

// AssertNotNil asserts that the value is not nil.
func AssertNotNil(t *testing.T, value any, message string, args ...any) {
	if isNil(value) {
		t.Errorf(message, args...)
	}
}

// AssertNotNilFatal asserts that the value is not nil. Results in a fatal error if the value is nil.
func AssertNotNilFatal(t *testing.T, value any, message string, args ...any) {
	if isNil(value) {
		t.Fatalf(message, args...)
	}
}

// AssertLengthZero asserts that the length of the value is 0.
func AssertLengthZero[T any](t *testing.T, value []T, message string, args ...any) {
	if len(value) > 0 {
		t.Errorf(message, args...)
	}
}

// AssertTrue asserts that the value is true.
func AssertTrue(t *testing.T, value bool, message string, args ...any) {
	if !value {
		t.Errorf(message, args...)
	}
}

// AssertFalse asserts that the value is false.
func AssertFalse(t *testing.T, value bool, message string, args ...any) {
	if value {
		t.Errorf(message, args...)
	}
}

// AssertEqual asserts that the value is equal to the expected value.
func AssertEqual(t *testing.T, value any, expected any, message string, args ...any) {
	if value != expected {
		t.Errorf(message, args...)
	}
}

// AssertNotEqual asserts that the value is not equal to the expected value.
func AssertNotEqual(t *testing.T, value any, expected any, message string, args ...any) {
	if value == expected {
		t.Errorf(message, args...)
	}
}

// AssertCast asserts that the value is of type T.
func AssertCast[T any](t *testing.T, value any, message string, args ...any) *T {
	objT, ok := value.(*T)
	if !ok {
		t.Errorf(message, args...)
		return nil
	}
	return objT
}

// AssertCastFatal asserts that the value is of type T. Results in a fatal error if the value is not of type T.
func AssertCastFatal[T any](t *testing.T, value any, message string, args ...any) *T {
	objT, ok := value.(*T)
	if !ok {
		t.Fatalf(message, args...)
		return nil
	}
	return objT
}
