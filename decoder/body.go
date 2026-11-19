package decoder

import (
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/alumigo/openapi/schema"
	baseSchema "github.com/alumigo/schema"
	"github.com/alumigo/wrapper"
)

func SchemaBody(param TransformerParameter) error {

	content := param.Operation.RequestBody.Content
	if content == nil {
		content = orderedmap.New[string, *v3.MediaType]()
		param.Operation.RequestBody.Content = content
	}

	shema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](param.Decoder)
	if !ok {
		return nil
	}

	contentTypes := param.Decoder.ContentTypes()

	for _, decoderContentType := range contentTypes {

		mime := decoderContentType.MIME()

		mediaType, ok2 := content.Get(mime)
		if !ok2 {
			mediaType = &v3.MediaType{}
		}

		result, ok3 := schema.SchemasAll(schema.NameParam{
			Schema:   shema.Schema().ConcreteNode(),
			Document: param.Document,
			Root:     param.NameRoots,
			Suffix:   "Body",
			Resolver: param.TransformerType,
			Mime:     mime,
		}, param.TransformerType, mediaType.Schema)

		if ok3 {
			mediaType.Schema = result
			content.Set(mime, mediaType)
		}
	}

	return nil

}
