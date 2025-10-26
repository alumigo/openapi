package encoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/encoder"
	openapi_decoder "github.com/aeralia/openapi/decoder"
	openapi_reflection_resolver "github.com/aeralia/openapi/reflection_resolver"
	openapi_schema "github.com/aeralia/openapi/schema"
	container2 "github.com/aeralia/value/container"
)

type ReflectionEncoder[Target any] interface {
	encoder.Encoder[Target]
	BodySchema() container2.Schema
	HeaderSchema() container2.Schema
}

type Struct[Target any] struct {
	ReflectionEncoder[Target]
	Resolvers []openapi_reflection_resolver.Resolver
	header    openapi_decoder.Decoder
	body      openapi_decoder.Decoder
}

func NewStruct[Target any](
	ReflectionEncoder ReflectionEncoder[Target],
	Resolvers []openapi_reflection_resolver.Resolver,
) Struct[Target] {

	return Struct[Target]{
		ReflectionEncoder: ReflectionEncoder,
		Resolvers:         Resolvers,
		header:            openapi_schema.NewReflection(ReflectionEncoder.HeaderSchema(), component.Header),
		body:              openapi_schema.NewReflection(ReflectionEncoder.BodySchema(), component.Body),
	}
}

func (this Struct[Target]) Unwrap() any {

	return this.ReflectionEncoder
}

func (this Struct[Target]) Header() openapi_schema.Schema {

	return this.header.Schema()
}
func (this Struct[Target]) Body() openapi_schema.Schema {

	return this.body.Schema()
}
