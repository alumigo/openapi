package resolver

import (
	"reflect"

	"github.com/aeralia/reflection/node"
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
		Kind: NewKind(reflect.Slice),
	}
}

func (this *Slice2) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {
		return "", false
	}
	//value := param
	//value.Schema = param.Schema.(*node.Slice).Element()

	return "array", true
	//return fmt.Sprintf("arrayOf.%s",
	//	param.Resolver.Name(value),
	//)
}

//func (this *Slice2) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Slice2) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	Ss := result.Schema()

	Ss.Type = []string{name}

	param2 := param
	param2.Schema = param2.Schema.(node.ElementNode).Element()

	// TODO MOVE TO RESOLVER
	//s := NewSchema()
	S, ok := param.Resolver.Schema(param2)
	if !ok {
		return nil, false
	}

	Ss.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
		A: S,
	}

	return result, true
}
