package encoder

import (
	"fmt"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/openapi/transformer/schema"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

func NewEncoderFn(param EncoderParam) error {

	if param.Encoder.Component() != component.Body {
		return nil
	}

	contentTypes := param.Encoder.ContentTypes()

	for _, contentType := range contentTypes {

		Schema, ok := wrapper.Unwraps[node.SchemaContainer](param.Encoder)
		if !ok {
			fmt.Println("TODO IMPLEMENT")
			return nil
		}

		//sc := resolver.NewSchema( /*resolver.Parameter{}*/ )

		if param.Response.Content == nil {
			param.Response.Content = orderedmap.New[string, *v3.MediaType]()
		}

		mime := contentType.MIME()
		mediaType, ok := param.Response.Content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			param.Response.Content.Set(mime, mediaType)
		}

		s, ok := param.TransformerSchema.Schema(schema.NameParam{
			Schema:   Schema.Schema(), /*.ConcreteNode()*/
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.TransformerSchema,
		})
		if !ok {
			continue
		}

		mediaType.Schema = s

	}

	return nil

}
