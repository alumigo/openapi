package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/openapi/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/option"
)

type OpenapiDescription interface {
	EmbeddedOpenapiDescription() []addressable.OpenapiDescription
}

func OpenapiDescriptionFactory(a any) ([]addressable.OpenapiDescription, bool) {

	v, ok := a.(OpenapiDescription)
	if ok {
		return v.EmbeddedOpenapiDescription(), true
	}

	return nil, false
}

func OpenapiDescriptionResolver(n schema.Schema, handler func(binder.Field, addressable.OpenapiDescription) error) error {

	return schema.EmbeddedStructFieldTypeExtractor(OpenapiDescriptionFactory, func(field schema.Schema, t addressable.OpenapiDescription) error {

		return option.NodeOf[binder.Field](func(field binder.Field) error {
			return handler(field, t)
		})(field)

	})(n)

}
