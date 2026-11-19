package schema

import (
	"reflect"
	"slices"

	"github.com/alumigo/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

type Slice struct {
	ComposeTypeKind
}

func NewSlice() *Slice {

	return &Slice{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Slice,
		},
	}
}

func (this *Slice) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {
		return "", false
	}

	return "array", true
}

func (this *Slice) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	Ss := result.Schema()
	Ss.Type = append(Ss.Type, "array")

	sliceNode, ok := param.Schema.(schema.ElementSchema)
	if !ok {
		return nil, false
	}

	elementParam := param
	elementParam.Schema = sliceNode.Element()

	// TODO MOVE TO RESOLVER
	S, ok := SchemasAll(elementParam, param.Resolver, nil)
	if !ok {
		return nil, false
	}

	Ss.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: S,
	}

	return result, true
}

func (this *Slice) DirectSchema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	result = UtilNotNilSchema(result)
	schemaResult := result.Schema()

	sliceNode, ok := param.Schema.(schema.ElementSchema)
	if !ok {
		return nil, false
	}

	Type := "array"
	if !slices.Contains(schemaResult.Type, Type) {
		schemaResult.Type = lo.Uniq(append(schemaResult.Type, Type))
	}
	param2 := param
	param2.Schema = sliceNode.Element()

	S, ok := SchemasAll(param2, param.Resolver, nil)
	if !ok {
		return nil, false
	}

	schemaResult.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: S,
	}

	return result, true
}
