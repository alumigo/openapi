package decoder

import (
	"fmt"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/alumigo/http_server/component"
	"github.com/alumigo/openapi/transformer/schema"
	baseSchema "github.com/alumigo/schema"
	"github.com/alumigo/wrapper"
)

func StructFn(param DecoderParam) error {

	sources := param.Decoder.Components()

	for _, source := range sources {

		switch source {
		case component.Body:
			return ToOpenApiBody(param)
		case component.Query:
		case component.Header:
			//return ToOpenApiParam(param)
		}
	}
	return nil
}

func ToOpenApiBody(param DecoderParam) error {

	content := param.Operation.RequestBody.Content
	if content == nil {
		content = orderedmap.New[string, *v3.MediaType]()
		param.Operation.RequestBody.Content = content
	}

	shema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](param.Decoder)

	if !ok {
		fmt.Println("TODO IMPLEMENT")
		return nil
	}

	contentTypes := param.Decoder.ContentTypes()

	for _, decoderContentType := range contentTypes {

		mime := decoderContentType.MIME()

		mediaType, ok := content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			content.Set(mime, mediaType)
		}

		SC := shema.Schema().ConcreteNode()
		_ = SC

		result, ok := schema.SchemasAll(schema.NameParam{
			Schema:   SC,
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.TransformerType,
		}, param.TransformerType, mediaType.Schema)

		if ok {
			mediaType.Schema = result
		}
	}

	return nil

}
