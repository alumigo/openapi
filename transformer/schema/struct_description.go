package schema

import (
	"reflect"

	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/openapi/binder/addressable"
	"github.com/alumigo/openapi/binder/embedded"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var descriptionType = reflect.TypeOf((*embedded.EmbeddedOpenapiDescription)(nil)).Elem()

type StructDescription struct {
}

func NewStructDescription() *StructDescription {

	return &StructDescription{}
}

func (this *StructDescription) Supports(rt NameParam) bool {

	return rt.Schema.Type().Implements(descriptionType) || reflect.PointerTo(rt.Schema.Type()).Implements(descriptionType)
}

func (this *StructDescription) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	ok := this.Supports(param)
	if !ok {
		return nil, false
	}

	dest, ok := NewStruct().SchemaProxyProperties(param)
	if !ok {
		return nil, false
	}

	err := embedded.OpenapiDescriptionResolver(param.Schema, func(n binder.Field, t addressable.OpenapiDescription) error {

		for _, name := range n.Names() {

			value, ok := dest.Get(name)
			if !ok {
				return nil
			}
			schema := value.Schema()
			if schema != nil {
				schema.Description = t.Description()
			}
		}

		return nil

	})
	if err != nil {
		// TODO FIX PANIC
		panic(err)
	}
	return result, true
}
