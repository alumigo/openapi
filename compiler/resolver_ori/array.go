package resolver_ori

import (
	"fmt"
	"reflect"
)

//func Array(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return KindFn(p, sp, []reflect.Kind{reflect.Array}, func(schema *base.Bindable) {
//
//		schema.Type = []string{"array"}
//		schema.MaxItems = lo.ToPtr(int64(p.Len()))
//
//	})
//
//}

type Array struct {
	Kind
}

func NewArray() *Array {

	return &Array{
		Kind: NewKind(reflect.Bool),
	}
}

func (this *Array) Name(param NameParam) string {

	return fmt.Sprintf("arrayOf.%s.%d",
		param.Resolver.Name(param),
		param.Reflection.Len(),
	)
}

func (this *Array) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}
