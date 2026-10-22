package schema

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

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

func (this *Pointer) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	element := param.Schema.ConcreteNode()
	clone := param
	clone.Schema = element

	return SchemasAll(clone, param.Resolver, result)

}
