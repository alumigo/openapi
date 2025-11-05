package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func Map(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return KindFn(p, sp, []reflect.Kind{reflect.Map}, func(schema *base.Schema) {

		schema.Type = []string{"object"}

		schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
			A: base.CreateSchemaProxy(&base.Schema{
				// TODO FIX ITEM TYPE
				Type: []string{"string"},
			}),
		}
	})

}
