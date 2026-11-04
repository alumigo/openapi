package schema

import (
	"reflect"
	"slices"

	"github.com/alumigo/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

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

func (this *Map) ElementSchema(param NameParam) (*base.SchemaProxy, bool) {

	Node, ok := param.Schema.(schema.MapSchema)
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
	baseSchema := result.Schema()

	Type := "object"
	if !slices.Contains(baseSchema.Type, Type) {
		baseSchema.Type = append(baseSchema.Type, Type)
	}

	baseSchema.AdditionalProperties = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: elementSchema,
	}

	return result, true
}
