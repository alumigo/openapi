package resolver

import (
	"fmt"
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func Map(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return KindFn(p, sp, []reflect.Kind{reflect.Map}, func(schema *base.Bindable) {
//
//		schema.Type = []string{"object"}
//
//		schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
//			A: base.CreateSchemaProxy(&base.Bindable{
//				// TODO FIX ITEM TYPE
//				Type: []string{"string"},
//			}),
//		}
//	})
//
//}

type Map struct {
	Kind
}

func NewMap() *Map {

	return &Map{
		Kind: NewKind(reflect.Map),
	}
}

func (this *Map) Name(param NameParam) string {

	key := param
	key.Schema = param.Schema.(*node.Map).Key()

	value := param
	value.Schema = param.Schema.(*node.Map).Element()

	return fmt.Sprintf("mapOf.%s.%s",
		param.Resolver.Name(key),
		param.Resolver.Name(value),
	)
}

func (this *Map) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"object"}

	value := param
	value.NameParam.Schema = param.NameParam.Schema.(*node.Map).Element()

	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: base.CreateSchemaProxy(&base.Schema{
			// TODO FIX ITEM TYPE
			Type: []string{param.Resolver.Name(value.NameParam)},
		}),
		//B: base.CreateSchemaProxy(&base.Bindable{
		//	// TODO FIX ITEM TYPE
		//	Type: []string{"string"},
		//}),
	}
}

func (this *Map) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"object"}

	value := param
	value.Schema = param.Schema.(*node.Map).Element()

	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: base.CreateSchemaProxy(&base.Schema{
			// TODO FIX ITEM TYPE
			Type: []string{param.Resolver.Name(param)},
		}),
		//B: base.CreateSchemaProxy(&base.Bindable{
		//	// TODO FIX ITEM TYPE
		//	Type: []string{"string"},
		//}),
	}

	return result
}
