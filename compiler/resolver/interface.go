package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func Interface(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "object", reflect.Interface)
//
//}

type Interface struct {
	Kind
}

func NewInterface() *Interface {

	return &Interface{
		Kind: NewKind(reflect.Interface),
	}
}

func (this *Interface) Name(param NameParam) string {

	return "object"
}

func (this *Interface) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}

func (this *Interface) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{this.Name(param)}

	return result
}
