package addressable

import (
	"github.com/aeralia/reflection/node/addressable"
)

type OpenapiDescription interface {
	addressable.Addressable
	Description() string
}

type OpenapiDescriptionStd[T any] struct {
	addressable.Addressable
	description string
}

func NewOpenapiDescription[T any](field *T, description string) *OpenapiDescriptionStd[T] {

	result := &OpenapiDescriptionStd[T]{
		Addressable: addressable.NewPointer(field),
		description: description,
	}

	return result
}

func (o *OpenapiDescriptionStd[T]) Description() string {
	return o.description
}
