package schema

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type String struct {
	Kind
}

func NewString() *String {

	return &String{
		Kind: NewKind(reflect.String),
	}
}

func (this *String) Name(param NameParam) (string, bool) {

	return "string", this.Supports(param)
}

func (this *String) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()
	schema.Type = []string{name}

	return result, true
}
