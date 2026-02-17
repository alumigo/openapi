package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//
//func Boolean(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "boolean", reflect.Bool)
//
//}

type Boolean struct {
	Kind
}

func NewBoolean() *Boolean {

	return &Boolean{
		Kind: NewKind(reflect.Bool),
	}
}

func (this *Boolean) Name(param NameParam) (string, bool) {

	return "boolean", this.Supports(param)
}

//func (this *Boolean) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Boolean) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})

	result.Schema().Type = []string{name}
	return result, true
}
