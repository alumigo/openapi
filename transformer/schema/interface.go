package schema

import (
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Interface struct {
	ComposeTypeKind
}

func NewInterface() *Interface {

	return &Interface{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Interface,
		},
	}
}

func (this *Interface) Name(param NameParam) (string, bool) {

	return "object", this.Supports(param)
}

func (this *Interface) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()
	Type := "object"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}

	return result, true
}
