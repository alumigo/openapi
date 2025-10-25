package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

func Object(p reflect.Type) *base.Schema {

	switch p.Kind() {
	case reflect.Interface, reflect.Map, reflect.Struct:
	default:
		return nil
	}

	return &base.Schema{
		Type: []string{"object"},
	}
}
