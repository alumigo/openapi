package resolver_ori

import (
	"fmt"
	"reflect"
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
	value.Reflection = param.Reflection.Elem()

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
