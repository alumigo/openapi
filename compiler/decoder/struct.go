package decoder

import (
	"fmt"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/openapi/compiler/resolver"
	schema2 "github.com/aeralia/value/schema"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

//type ReflectionDecoder[Target any] interface {
//	decoder.DecoderT[Target]
//	Bindable() container2.Bindable
//}

type Struct struct {
	DecoderT  decoder.Decoder
	Roots     []string
	Parameter resolver.Parameter
	//ReflectionDecoder[Target]
	//Resolvers []openapi_reflection_resolver.Resolver
}

func NewStruct(
	Decoder decoder.Decoder,
	Roots []string,
	Parameter resolver.Parameter,
	// Resolvers []openapi_reflection_resolver.Resolver,
) *Struct {

	return &Struct{
		DecoderT:  Decoder,
		Roots:     Roots,
		Parameter: Parameter,
		//Resolvers:         Resolvers,
		//OpenApiDecoder:    schema.NewReflection(DecoderT.Bindable(), DecoderT.Source()),
		//OpenApiDecoder: openapi_schema.NewReflection(DecoderT.Bindable(), component.BodyT),
	}
}

func (this *Struct) Unwrap() any {

	return this.DecoderT
}

func (this *Struct) ToOpenApi(document *v3.Document, operation *v3.Operation, res resolver.Resolver) {

	source := this.DecoderT.Source()
	if source == component.Body {

		this.toOpenApiBody(document, operation, res)
	}

}

func (this *Struct) toOpenApiBody(document *v3.Document, operation *v3.Operation, res resolver.Resolver) {

	content := operation.RequestBody.Content
	if content == nil {
		content = orderedmap.New[string, *v3.MediaType]()
		operation.RequestBody.Content = content
	}

	shema, ok := wrapper.Unwraps[schema2.SchemaContainer](this.DecoderT)
	//shema, ok := this.DecoderT.(schema2.SchemaContainer)
	if !ok {
		fmt.Println("TODO IMPLEMENT")
		return
	}

	openApiSchema := resolver.NewSchema( /*shema.Schema(), res, this.Roots, */ this.Parameter /*, document*/)
	contentTypes := this.DecoderT.ContentTypes()
	for _, decoderContentType := range contentTypes {

		mime := decoderContentType.MIME()

		mediaType, ok := content.Get(mime)
		if !ok {
			mediaType = &v3.MediaType{}
			content.Set(mime, mediaType)
		}

		//name := openApiSchema.Name()

		mediaType.Schema = openApiSchema.Schema(resolver.NameParam{
			Schema:   shema.Schema(),
			Document: document,
			Root:     this.Roots,
			Resolver: res,
		})

		//componentSchema, ok := document.Components.Schemas.Get(name)
		//if !ok {
		//	componentSchema = base.CreateSchemaProxy(&base.Schema{})
		//	document.Components.Schemas.Set(name, componentSchema)
		//}
		//openApiSchema.Schema(componentSchema)

		//
		//name := openApiSchema.Name()
		//
		//mediaType.Schema = openApiSchema.SchemaProxy()
		//
		//componentSchema, ok := document.Components.Schemas.Get(name)
		//if !ok {
		//	componentSchema = base.CreateSchemaProxy(&base.Schema{})
		//	document.Components.Schemas.Set(name, componentSchema)
		//}
		//openApiSchema.Schema(componentSchema)
	}

	return

}
