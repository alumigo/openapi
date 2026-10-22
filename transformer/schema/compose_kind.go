package schema

import (
	"reflect"
)

type ComposeTypeKind struct {
	kind reflect.Kind
}

func (b ComposeTypeKind) Supports(rt NameParam) bool {

	return rt.Schema.Type().Kind() == b.kind

}
