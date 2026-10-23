package schema

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

type Array struct {
	ComposeTypeKind
}

func NewArray() *Array {

	return &Array{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Array,
		},
	}
}

func (this *Array) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result, ok = NewSlice().DirectSchema(param, result)
	if !ok {
		return nil, false
	}

	baseSchema := result.Schema()
	baseSchema.MaxItems = lo.ToPtr(int64(param.Schema.Type().Len()))

	return result, true
}
