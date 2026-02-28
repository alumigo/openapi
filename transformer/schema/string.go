package schema

import (
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type String struct {
	ComposeTypeKind
}

func NewString() *String {

	result := &String{}
	result.ComposeTypeKind = ComposeTypeKind{
		kind: reflect.String,
		//schema: result,
	}
	return result
}

//func (this *String) Name(param NameParam) (string, bool) {
//
//	return "string", this.Supports(param)
//}

func (this *String) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "string"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}

	return result, true
}
