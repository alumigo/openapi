package decoder

import (
	"fmt"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/openapi/transformer/schema"
	"github.com/aeralia/reflection/node"
	"github.com/aeralia/wrapper/wrapper"
)

func StructFn(param DecoderParam) error {

	source := param.Decoder.Source()
	switch source {
	case component.Body:
		return ToOpenApiBody(param)
	case component.Query:
	case component.Header:
		return ToOpenApiParam(param)
	}
	return nil
}

func ToOpenApiParam( /*Type component.Component,*/ param DecoderParam) error {

	shema, ok := wrapper.Unwraps[node.SchemaContainer](param.Decoder)
	if !ok {
		fmt.Println("TODO IMPLEMENT")
		return nil
	}

	om := orderedmap.New[string, *base.SchemaProxy]()

	SC := shema.Schema().ConcreteNode()

	Str, ok := SC.(node.StructNode)

	if ok {

		pp := schema.NameParam{
			Schema:   shema.Schema(),
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.TransformerType,
		}

		schema.Properties(Str, pp, om)

		for k, value := range om.FromNewest() {

			p := &v3.Parameter{
				Name: k,
				In:   param.Decoder.Source().String(),
				//Description: "the priority of the status",
				Schema: value,
				//Extensions:  extMap,
			}

			param.Operation.Parameters = append(param.Operation.Parameters, p)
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

	shema, ok := wrapper.Unwraps[node.SchemaContainer](param.Decoder)
	//shema, ok := this.DecoderT.(schema2.SchemaContainer)
	if !ok {
		fmt.Println("TODO IMPLEMENT")
		return nil
	}

	//openApiSchema := resolver.NewSchema( /*shema.Schema(), res, this.Roots, */ /*this.Parameter*/ /*, document*/ )
	//_ = openApiSchema
	contentTypes := param.Decoder.ContentTypes()

	for _, decoderContentType := range contentTypes {

		mime := decoderContentType.MIME()

		mediaType, ok := content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			content.Set(mime, mediaType)
		}

		//name := openApiSchema.Name()
		SC := shema.Schema().ConcreteNode()
		_ = SC

		result, ok := param.TransformerType.Schema(schema.NameParam{
			Schema:   SC,
			Document: param.Document,
			Root:     param.Roots,
			Resolver: param.TransformerType,
		})

		if ok {
			mediaType.Schema = result
		}

	}

	return nil

}
