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

func EncoderFn(value TransformerParameter) error {

	encoders, ok := encoder.FilterComponentAny(value.Encoder, component.Body)
	if !ok {
		return nil
	}

	for enc := range encoders.IterateAny {

		contentTypes := enc.ContentTypes()

		for _, contentType := range contentTypes {

			var Schema baseSchema.SchemaContainer

			Schema, ok = wrapper.Unwraps[baseSchema.SchemaContainer](enc)
			if !ok {
				fmt.Println("TODO IMPLEMENT")
				return nil
			}

			if value.Response.Content == nil {
				value.Response.Content = orderedmap.New[string, *v3.MediaType]()
			}

			var mediaType *v3.MediaType
			mime := contentType.MIME()
			mediaType, ok = value.Response.Content.Get(mime)
			if !ok {
				mediaType = &v3.MediaType{}
				value.Response.Content.Set(mime, mediaType)
			}

			var result *base.SchemaProxy
			Param := schema.NameParam{
				Schema:   Schema.Schema(),
				Document: value.Document,
				Root:     value.Roots,
				Suffix:   "Body",
				Resolver: value.TransformerSchema,
			}
			result, ok = schema.SchemasAll(Param, value.TransformerSchema, mediaType.Schema)
			if ok {
				mediaType.Schema = result
			}

		}
	}
	return nil

}
