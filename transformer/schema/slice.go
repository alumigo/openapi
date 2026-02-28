package schema

import (
	"reflect"
	"slices"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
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

	sliceNode, ok := param.Schema.(node.ElementNode)
	if !ok {
		return nil, false
	}

	elementParam := param
	elementParam.Schema = sliceNode.Element()

	// TODO MOVE TO RESOLVER
	//s := NewStruct()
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
	schema := result.Schema()

	sliceNode, ok := param.Schema.(node.ElementNode)
	if !ok {
		return nil, false
	}

	Type := "array"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}
	param2 := param
	param2.Schema = sliceNode.Element()

	S, ok := SchemasAll(param2, param.Resolver, nil)
	if !ok {
		return nil, false
	}

	schema.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: S,
	}

	return result, true
}
