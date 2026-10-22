package schema

import (
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Boolean struct {
	ComposeTypeKind
}

func NewBoolean() *Boolean {

	return &Boolean{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Bool,
		},
	}
}

func (this *Boolean) Name(param NameParam) (string, bool) {

	return "boolean", this.Supports(param)
}

func (this *Boolean) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "boolean"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}
	return result, true
}
