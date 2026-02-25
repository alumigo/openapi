package schema

import (
	"reflect"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Slice struct {
	Kind
}

func NewSlice() *Slice {

	return &Slice{
		Kind: NewKind(reflect.Slice),
	}
}

func (this *Slice) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {
		return "", false
	}

	return "array", true
}

func (this *Slice) Schema(param NameParam) (*base.SchemaProxy, bool) {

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
