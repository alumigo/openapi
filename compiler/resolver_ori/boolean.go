package resolver_ori

import (
	"reflect"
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

func (this *Boolean) Name(_ NameParam) string {

	return "boolean"
}

func (this *Boolean) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}
