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

func (this *Array) Name(param NameParam) (string, bool) {

	ok := this.Supports(param)
	if !ok {
		return "", false
	}

	value := param
	value.Schema = param.Schema.(node.ElementNode).Element()

	valueName, ok := param.Resolver.Name(value)
	if !ok {
		return "", false
	}

	length := param.Schema.(node.ElementNode).Type().Len()

	return fmt.Sprintf("arrayOf.%s.%d", valueName, length), true
}

//func (this *Array) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Array) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})

	result.Schema().Type = []string{name}
	return result, true
}
