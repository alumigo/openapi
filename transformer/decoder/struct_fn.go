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

//func ToOpenApiParam( /*Type component.Component,*/ param DecoderParam) error {
//
//	shema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](param.Decoder)
//	if !ok {
//		fmt.Println("TODO IMPLEMENT")
//		return nil
//	}
//
//	//om := orderedmap.New[string, *base.SchemaProxyRef]()
//
//	SC := shema.Schema().ConcreteNode()
//
//	Str, ok := SC.(baseSchema.StructNode)
//
//	if ok {
//
//		pp := schema.NameParam{
//			Schema:   shema.Schema(),
//			Document: param.Document,
//			Root:     param.Roots,
//			Resolver: param.TransformerType,
//		}
//
//		for _, value := range schema.PropertiesMap(Str, pp) {
//
//			p := &v3.Parameter{
//				Name: value.Key,
//				In:   param.Decoder.Source().String(),
//				//StructDescription: "the priority of the status",
//				Schema: value.Value,
//				//Extensions:  extMap,
//			}
//
//			param.Operation.Parameters = append(param.Operation.Parameters, p)
//		}
//	}
//	return nil
//
//}

func ToOpenApiBody(param DecoderParam) error {

	content := param.Operation.RequestBody.Content
	if content == nil {
		content = orderedmap.New[string, *v3.MediaType]()
		param.Operation.RequestBody.Content = content
	}

	shema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](param.Decoder)
	//shema, ok := this.DecoderT.(schema2.SchemaContainer)
	if !ok {
		fmt.Println("TODO IMPLEMENT")
		return nil
	}

	//openApiSchema := resolver.NewStruct( /*shema.Struct(), res, this.Roots, */ /*this.Parameter*/ /*, document*/ )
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
