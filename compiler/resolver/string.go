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

func (this *String2) Name(param NameParam) string {

	return "string"
}

func (this *String2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}

func (this *String2) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()
	schema.Type = []string{this.Name(param)}

	return result
}
