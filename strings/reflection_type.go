package strings

import (
	"reflect"
)

func ReflectionType(ref reflect.Type) string {

	switch ref.Kind() {
	case reflect.Slice:
		return "array"
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "bool"
	case reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64,
		reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64:
		return "integer"
	case reflect.Float32,
		reflect.Float64,
		reflect.Complex64,
		reflect.Complex128:
		return "number"
	case reflect.Array:
		return "array"
	case reflect.Chan, reflect.Uintptr,
		reflect.Ptr,
		reflect.Func,
		reflect.UnsafePointer,
		reflect.Invalid:
		return ""
	case reflect.Interface, reflect.Map,
		reflect.Struct:
		return "object"
	default:
		return ""
	}

}
