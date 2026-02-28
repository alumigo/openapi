package schema

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//func String(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	return ComposeTypeKind(p, sp, "string", reflect.String)
//
//}

type Pointer struct {
	ComposeTypeKind
}

func NewPointer() *Pointer {

	return &Pointer{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Pointer,
		},
	}
}

//func (this *Pointer) Name(param NameParam) (string, bool) {
//
//	ok := this.Supports(param)
//	if !ok {
//		return "", false
//	}
//
//	element := param.Schema.(node.ElementNode).Element()
//	clone := param
//	clone.Schema = element
//
//	return param.Resolver.Name(clone)
//
//}

//func (this *Pointer) ApplySchema(param ApplySchemaParam) {
//
//	//element := param.NameParam.Struct.(node.ElementNode).Element()
//	//paramClone := param.NameParam
//	//paramClone.Struct = element
//	//
//	//return param.Schema.Name(clone)
//	//
//	//schema.Type = []string{this.Name(param.NameParam)}
//}

func (this *Pointer) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	//elementNode, ok := param.Schema.(node.ElementNode)
	//if !ok {
	//	return nil, false
	//}

	element := param.Schema.ConcreteNode()
	clone := param
	clone.Schema = element

	return SchemasAll(clone, param.Resolver, result)

	//result := base.CreateSchemaProxy(&base.Struct{})
	//schema := result.Struct()
	//schema.Type = []string{this.Name(param)}
	//
	//return result
}
