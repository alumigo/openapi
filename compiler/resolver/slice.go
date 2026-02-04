package resolver

import (
	"fmt"
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func slice(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "array", reflect.slice)
//
//}

type Slice2 struct {
	Kind
}

func NewSlice2() *Slice2 {

	return &Slice2{
		Kind: NewKind(reflect.Bool),
	}
}

func (this *Slice2) Name(param NameParam) string {

	value := param
	value.Schema = *param.Schema.Element

	return fmt.Sprintf("arrayOf.%s",
		param.Resolver.Name(value),
	)
}

func (this *Slice2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}

func (this *Slice2) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{this.Name(param)}

	return result
}
