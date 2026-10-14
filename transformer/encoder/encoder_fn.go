package encoder

import (
	"fmt"

	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/openapi/transformer/schema"
	baseSchema "github.com/alumigo/schema"
	"github.com/alumigo/wrapper"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

func NewEncoderFn(value EncoderParam) error {

	enc, ok := encoder.FilterComponent(value.Encoder, component.Body)
	param := value
	param.Encoder = enc
	if !ok {
		return nil
	}

	contentTypes := param.Encoder.ContentTypes()

	for _, contentType := range contentTypes {

		Schema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](param.Encoder)
		if !ok {
			fmt.Println("TODO IMPLEMENT")
			return nil
		}

		if param.Response.Content == nil {
			param.Response.Content = orderedmap.New[string, *v3.MediaType]()
		}

		var mediaType *v3.MediaType
		mime := contentType.MIME()
		mediaType, ok = param.Response.Content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			param.Response.Content.Set(mime, mediaType)
		}

		var result *base.SchemaProxy
		Param := schema.NameParam{
			Schema:   Schema.Schema(),
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.TransformerSchema,
		}
		result, ok = schema.SchemasAll(Param, param.TransformerSchema, mediaType.Schema)
		if ok {
			mediaType.Schema = result
		}

	}

	return nil

}
