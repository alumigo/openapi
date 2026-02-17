package resolver

import (
	"fmt"
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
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
		Kind: NewKind(reflect.Array),
	}
}

func (this *Array) Name(param NameParam) string {

	value := param
	value.Schema = param.Schema.(*node.Array).Element()

	return fmt.Sprintf("arrayOf.%s.%d",
		param.Resolver.Name(value),
		param.Schema.(*node.Array).Type().Len(),
	)
}

func (this *Array) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{this.Name(param.NameParam)}
}

func (this *Array) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})

	result.Schema().Type = []string{this.Name(param)}
	return result
}
