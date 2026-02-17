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

func (this *Map) Name(param NameParam) (string, bool) {

	ok := this.Supports(param)
	if !ok {
		return "", false
	}

	key := param
	key.Schema = param.Schema.(node.MapNode).Key()

	value := param
	value.Schema = param.Schema.(node.MapNode).Element()

	keyName, ok := param.Resolver.Name(key)
	if !ok {
		return "", false
	}
	valueName, ok := param.Resolver.Name(value)
	if !ok {
		return "", false
	}

	return fmt.Sprintf("mapOf.%s.%s", keyName, valueName), true
}

//func (this *Map) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"object"}
//
//	value := param
//	value.NameParam.Schema = param.NameParam.Schema.(*node.Map).Element()
//
//	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
//		A: base.CreateSchemaProxy(&base.Schema{
//			// TODO FIX ITEM TYPE
//			Type: []string{param.Resolver.Name(value.NameParam)},
//		}),
//		//B: base.CreateSchemaProxy(&base.Bindable{
//		//	// TODO FIX ITEM TYPE
//		//	Type: []string{"string"},
//		//}),
//	}
//}

func (this *Map) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"object"}

	value := param
	value.Schema = param.Schema.(node.MapNode).Element()

	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: base.CreateSchemaProxy(&base.Schema{
			// TODO FIX ITEM TYPE
			Type: []string{name},
		}),
		//B: base.CreateSchemaProxy(&base.Bindable{
		//	// TODO FIX ITEM TYPE
		//	Type: []string{"string"},
		//}),
	}

	return result, true
}
