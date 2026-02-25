package embedded

import (
	"github.com/aeralia/http_binder/binder"
	"github.com/aeralia/openapi/binder/addressable"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/reflection/node/embedded"
	"github.com/aeralia/reflection/node/option"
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

func OpenapiDescriptionResolver(n node.Node) error {

	return embedded.ResolverStructField(OpenapiDescriptionFactory, func(field node.Node, t addressable.OpenapiDescription) error {

		return option.NodeOf(func(n binder.Bind) error {

			//n.AddConversions(t.OpenapiDescriptions())
			return nil

		})(field)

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
