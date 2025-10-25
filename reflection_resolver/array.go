package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

func Array(p reflect.Type) *base.Schema {

	switch p.Kind() {
	case reflect.Slice, reflect.Array:
	default:
		return nil
	}
	schema := &base.Schema{
		Type: []string{"array"},
	}
	return schema

}
