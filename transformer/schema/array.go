package schema

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

//func Array(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	return KindFn(p, sp, []reflect.ComposeTypeKind{reflect.Array}, func(schema *base.Bindable) {
//
//		schema.Type = []string{"array"}
//		schema.MaxItems = lo.ToPtr(int64(p.Len()))
//
//	})
//
//}

type Array struct {
	ComposeTypeKind
}

func NewArray() *Array {

	return &Array{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Array,
		},
	}
}

//
//func (this *Array) Name(param NameParam) (string, bool) {
//
//	ok := this.Supports(param)
//	if !ok {
//		return "", false
//	}
//
//	value := param
//	value.Schema = param.Schema.(node.ElementNode).Element()
//
//	valueName, ok := param.Resolver.Name(value)
//	if !ok {
//		return "", false
//	}
//
//	length := param.Schema.(node.ElementNode).Type().Len()
//
//	return fmt.Sprintf("arrayOf.%s.%d", valueName, length), true
//}

//func (this *Array) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Struct.Struct()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Array) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	result, ok = NewSlice().DirectSchema(param, result)
	if !ok {
		return nil, false
	}

	Ss := result.Schema()
	Ss.MaxItems = lo.ToPtr(int64(param.Schema.Type().Len()))

	return result, true
}
