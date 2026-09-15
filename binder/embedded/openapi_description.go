package embedded

import (
	"github.com/alumigo/http_binder/binder"
	"github.com/alumigo/openapi/binder/addressable"
	"github.com/alumigo/schema"
	"github.com/alumigo/schema/embedded"
	"github.com/alumigo/schema/option"
)

type EmbeddedOpenapiDescription interface {
	EmbeddedOpenapiDescription() []addressable.OpenapiDescription
}

func OpenapiDescriptionFactory(a any) ([]addressable.OpenapiDescription, bool) {

	v, ok := a.(EmbeddedOpenapiDescription)
	if ok {
		return v.EmbeddedOpenapiDescription(), true
	}

	return nil, false
}

func OpenapiDescriptionResolver(n schema.Node, handler func(binder.Field, addressable.OpenapiDescription) error) error {

	return embedded.ResolverStructField(OpenapiDescriptionFactory, func(field schema.Node, t addressable.OpenapiDescription) error {

		return option.NodeOf[binder.Field](func(field binder.Field) error {
			return handler(field, t)
		})(field)

		//return option.NodeOf[binder.Field](func(n binder.Field) error {
		//
		//	for _, name := range n.Names() {
		//
		//		value, ok := dest.Get(name)
		//		if !ok {
		//			return nil
		//		}
		//		value.Schema().Description = t.Description()
		//	}
		//
		//	return nil
		//
		//})(field)

	})(n)

}

//type OpenapiDescription[T any] struct {
//	addressable.Addressable
//	openapiDescription.OpenapiDescriptionsT[T]
//}
//
//func NewOpenapiDescription[T any](field *T, openapiDescriptions ...openapiDescription.OpenapiDescriptionT[T]) *OpenapiDescription[T] {
//
//	result := &OpenapiDescription[T]{
//		Addressable:  addressable.NewPointer(field),
//		OpenapiDescriptionsT: openapiDescriptions,
//	}
//
//	return result
//}
//
//func (this *OpenapiDescription[T]) Apply(n node.Node) error {
//
//	bind, ok := n.(binder.Bind)
//	if ok {
//		bind.AddOpenapiDescriptions(this.OpenapiDescriptions())
//	}
//
//	return nil
//}
