package schema

import (
	"reflect"
	"slices"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func Map(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	return KindFn(p, sp, []reflect.ComposeTypeKind{reflect.Map}, func(schema *base.Bindable) {
//
//		schema.Type = []string{"object"}
//
//		schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxyRef, bool]{
//			A: base.CreateSchemaProxy(&base.Bindable{
//				// TODO FIX ITEM TYPE
//				Type: []string{"string"},
//			}),
//		}
//	})
//
//}

type Map struct {
	ComposeTypeKind
}

func NewMap() *Map {

	return &Map{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Map,
		},
	}
}

//func (this *Map) Name(param NameParam) (string, bool) {
//
//	ok := this.Supports(param)
//	if !ok {
//		return "", false
//	}
//
//	key := param
//	key.Schema = param.Schema.(node.MapNode).Key()
//
//	value := param
//	value.Schema = param.Schema.(node.MapNode).Element()
//
//	keyName, ok := param.Resolver.Name(key)
//	if !ok {
//		return "", false
//	}
//	valueName, ok := param.Resolver.Name(value)
//	if !ok {
//		return "", false
//	}
//
//	return fmt.Sprintf("mapOf.%s.%s", keyName, valueName), true
//}

//func (this *Map) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Struct.Struct()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"object"}
//
//	value := param
//	value.NameParam.Struct = param.NameParam.Struct.(*node.Map).Element()
//
//	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxyRef, bool]{
//		A: base.CreateSchemaProxy(&base.Struct{
//			// TODO FIX ITEM TYPE
//			Type: []string{param.Schema.Name(value.NameParam)},
//		}),
//		//B: base.CreateSchemaProxy(&base.Bindable{
//		//	// TODO FIX ITEM TYPE
//		//	Type: []string{"string"},
//		//}),
//	}
//}

func (this *Map) ElementSchema(param NameParam) (*base.SchemaProxy, bool) {

	Node, ok := param.Schema.(node.MapNode)
	if !ok {
		return nil, false
	}
	elementParam := param
	elementParam.Schema = Node.Element()

	return SchemasAll(elementParam, param.Resolver, nil)
}

func (this *Map) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	elementSchema, ok := this.ElementSchema(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "object"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}

	schema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: elementSchema,
	}

	return result, true
}
