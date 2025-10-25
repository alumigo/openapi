package decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	openapi_reflection_resolver "github.com/aeralia/openapi/reflection_resolver"
	openapi_schema "github.com/aeralia/openapi/schema"
	"github.com/aeralia/reflection/container"
)

type OpenApiDecoder = Decoder

type ReflectionDecoder[Target any] interface {
	decoder.Decoder[Target]
	Reflection() container.Assign
}

type Struct[Target any] struct {
	OpenApiDecoder
	ReflectionDecoder[Target]
	Resolvers []openapi_reflection_resolver.Resolver
}

func NewStruct[Target any](
	Decoder ReflectionDecoder[Target],
	Resolvers []openapi_reflection_resolver.Resolver,
) *Struct[Target] {

	return &Struct[Target]{
		ReflectionDecoder: Decoder,
		Resolvers:         Resolvers,
		//OpenApiDecoder:    schema.NewReflection(Decoder.Reflection(), Decoder.Source()),
		OpenApiDecoder: openapi_schema.NewReflection(Decoder.Reflection(), component.Body),
	}
}

func (this *Struct[Target]) Unwrap() any {

	return this.ReflectionDecoder
}
