package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

func String(p reflect.Type) *base.Schema {

	if p.Kind() != reflect.String {
		return nil
	}

	schema := &base.Schema{
		Type: []string{"string"},
	}
	return schema

}
