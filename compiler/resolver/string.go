package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func String(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "string", reflect.String)
//
//}

type String2 struct {
	Kind
}

func NewString2() *String2 {

	return &String2{
		Kind: NewKind(reflect.String),
	}
}

func (this *String2) Name(param NameParam) (string, bool) {

	return "string", this.Supports(param)
}

//func (this *String2) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *String2) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()
	schema.Type = []string{name}

	return result, true
}
