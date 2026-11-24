package embedded

import (
	"github.com/alumigo/binder"
	"github.com/alumigo/openapi/binder/addressable"
	"github.com/alumigo/schema"
)

type OpenapiDescription interface {
	EmbeddedOpenapiDescription() ([]addressable.OpenapiDescription, error)
}

func OpenapiDescriptionFactory(a any) ([]addressable.OpenapiDescription, bool, error) {

	v, ok := a.(OpenapiDescription)
	if ok {
		result, err := v.EmbeddedOpenapiDescription()
		if err != nil {
			return nil, false, err
		}
		return result, true, nil
	}

	return nil, false, nil
}

func OpenapiDescriptionResolver(n schema.Schema, handler func(binder.Field, addressable.OpenapiDescription) error) error {

	return schema.EmbeddedStructFieldTypeExtractor(OpenapiDescriptionFactory, func(field schema.Schema, t addressable.OpenapiDescription) error {

		return schema.NodeOf[binder.Field](func(field binder.Field) error {
			return handler(field, t)
		})(field)

	})(n)

}
