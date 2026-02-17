package resolver

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func String(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "string", reflect.String)
//
//}

type Pointer struct {
	Kind
}

func NewPointer() *Pointer {

	return &Pointer{
		Kind: NewKind(reflect.Pointer),
	}
}

func (this *Pointer) Name(param NameParam) (string, bool) {

	ok := this.Supports(param)
	if !ok {
		return "", false
	}

	element := param.Schema.(node.ElementNode).Element()
	clone := param
	clone.Schema = element

	return param.Resolver.Name(clone)

}

//func (this *Pointer) ApplySchema(param ApplySchemaParam) {
//
//	//element := param.NameParam.Schema.(node.ElementNode).Element()
//	//paramClone := param.NameParam
//	//paramClone.Schema = element
//	//
//	//return param.Resolver.Name(clone)
//	//
//	//schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Pointer) Schema(param NameParam) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	element := param.Schema.(node.ElementNode).Element()
	clone := param
	clone.Schema = element

	return param.Resolver.Schema(clone)

	//result := base.CreateSchemaProxy(&base.Schema{})
	//schema := result.Schema()
	//schema.Type = []string{this.Name(param)}
	//
	//return result
}
