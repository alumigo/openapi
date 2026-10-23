package schema

import (
	"fmt"
	"reflect"

	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/openapi/binder/addressable"
	"github.com/alumigo/openapi/binder/embedded"
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var descriptionType = reflect.TypeOf((*embedded.OpenapiDescription)(nil)).Elem()

type StructDescription struct {
}

func NewStructDescription() *StructDescription {

	return &StructDescription{}
}

func (this *StructDescription) Supports(rt NameParam) bool {

	return rt.Schema.Type().Implements(descriptionType) || reflect.PointerTo(rt.Schema.Type()).Implements(descriptionType)
}

func (this *StructDescription) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	if !this.Supports(param) {
		return nil, false
	}

	structInstance := NewStruct()

	schemaProxy, dest, ok := structInstance.SchemaProxyProperties(param)
	if !ok {
		return nil, false
	}

	isSet := false

	err := embedded.OpenapiDescriptionResolver(param.Schema, func(n binder.Field, t addressable.OpenapiDescription) error {

		for _, name := range n.Names() {

			value, ok2 := dest.Get(name)
			if !ok2 {
				return nil
			}
			schema := value.Schema()
			if schema != nil {
				schema.Description = t.Description()
				isSet = true
			}
		}

		return nil

	})
	if err != nil {
		fmt.Printf("%s", err)
		return nil, false
	}

	if isSet {

		name, ok3 := structInstance.Name(param)
		if ok3 {
			param.Document.Components.Schemas.Set(name, schemaProxy)
			return result, true
		}
	}
	return nil, false
}
