package encoder

import (
	"fmt"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/openapi/compiler/resolver"

	schema2 "github.com/aeralia/value/schema"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Struct struct {
}

func NewBody() *Struct {

	return &Struct{}
}

type Parameter struct {
	Document *v3.Document
	Response *v3.Response
	Encoder  encoder.Encoder
	Resolver resolver.Resolver
	Roots    []string
}

func (this *Struct) ToOpenApi(param Parameter) {

	if param.Encoder.Component() != component.Body {
		return
	}

	contentTypes := param.Encoder.ContentTypes()

	for _, contentType := range contentTypes {

		Schema, ok := wrapper.Unwraps[schema2.SchemaContainer](param.Encoder)
		if !ok {
			fmt.Println("TODO IMPLEMENT")
			return
		}

		sc := resolver.NewSchema(resolver.Parameter{})

		if param.Response.Content == nil {
			param.Response.Content = orderedmap.New[string, *v3.MediaType]()
		}

		mime := contentType.MIME()
		mediaType, ok := param.Response.Content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			param.Response.Content.Set(mime, mediaType)
		}

		mediaType.Schema = sc.Schema(resolver.NameParam{
			Schema:   Schema.Schema(),
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.Resolver,
		})

	}

}
