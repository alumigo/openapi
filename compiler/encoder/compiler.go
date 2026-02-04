package encoder

import (
	"fmt"

	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/openapi/compiler/resolver"

	schema2 "github.com/aeralia/value/schema"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Struct[Target any] struct {
	encoder.Encoder /*T[Target]*/
	Roots           []string
	Parameter       resolver.Parameter
}

func NewStruct[Target any](
	Encoder encoder.Encoder, /*T[Target]*/
	Roots []string,
	Parameter resolver.Parameter,
) *Struct[Target] {

	return &Struct[Target]{
		//EncoderT:  Encoder,
		Encoder:   Encoder,
		Roots:     Roots,
		Parameter: Parameter,
	}
}

func (this *Struct[Target]) Unwrap() any {
	return this.Encoder
}

func (this *Struct[Target]) ToOpenApi(document *v3.Document, response *v3.Response, res resolver.Resolver) {

	contentTypes := this.Encoder.ContentTypes()

	//operation.Responses.Codes.Get(this.)
	for _, contentType := range contentTypes {

		Schema, ok := wrapper.Unwraps[schema2.SchemaContainer](this.Encoder)
		if !ok {
			//panic("content type is not an EncoderT Bindable[Target]")
			fmt.Println("TODO IMPLEMENT")
			return
		}
		//for _, Schema := range schemas.Schema() {

		sc := resolver.NewSchema( /*Schema, res, this.Roots, */ this.Parameter /*, document*/)

		if response.Content == nil {
			response.Content = orderedmap.New[string, *v3.MediaType]()
		}

		mime := contentType.MIME()
		mediaType, ok := response.Content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			response.Content.Set(mime, mediaType)
		}

		//name := sc.Name()
		//schemaProxy, ok := document.Components.Schemas.Get(name)
		//if !ok {
		//	schemaProxy = base.CreateSchemaProxy(&base.Schema{})
		//	document.Components.Schemas.Set(name, schemaProxy)
		//}
		//
		//sc.Schema(schemaProxy)
		mediaType.Schema = sc.Schema(resolver.NameParam{
			Schema:   Schema.Schema(),
			Document: document,
			Root:     this.Roots,
			Resolver: res,
		})
		//mediaType.Schema = sc.SchemaProxy()
		//}

	}

}
