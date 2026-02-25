package encoder

//
//import (
//	"fmt"
//
//	"github.com/aeralia/http_server/component"
//	"github.com/aeralia/http_server/encoder"
//	"github.com/aeralia/openapi/resolver"
//	"github.com/aeralia/reflection/node"
//
//	"github.com/aeralia/wrapper/wrapper"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//)
//
//type Struct struct {
//}
//
//func NewBody() *Struct {
//
//	return &Struct{}
//}
//
//type Parameter struct {
//	Document *v3.Document
//	Response *v3.Response
//	TransformerEncoder  encoder.TransformerEncoder
//	Resolver resolver.Resolver
//	Roots    []string
//}
//
//func (this *Struct) ToOpenApi(param Parameter) {
//
//	if param.TransformerEncoder.Component() != component.Body {
//		return
//	}
//
//	contentTypes := param.TransformerEncoder.ContentTypes()
//
//	for _, contentType := range contentTypes {
//
//		Schema, ok := wrapper.Unwraps[node.SchemaContainer](param.TransformerEncoder)
//		if !ok {
//			fmt.Println("TODO IMPLEMENT")
//			return
//		}
//
//		//sc := resolver.NewSchema( /*resolver.Parameter{}*/ )
//
//		if param.Response.Content == nil {
//			param.Response.Content = orderedmap.New[string, *v3.MediaType]()
//		}
//
//		mime := contentType.MIME()
//		mediaType, ok := param.Response.Content.Get(mime)
//		if !ok {
//			mediaType = &v3.MediaType{}
//			param.Response.Content.Set(mime, mediaType)
//		}
//
//		schema, ok := param.Resolver.Schema(resolver.NameParam{
//			Schema:   Schema.Schema(), /*.ConcreteNode()*/
//			Document: param.Document,
//			Root:     param.Roots,
//			Resolver: param.Resolver,
//		})
//		if !ok {
//			continue
//		}
//
//		mediaType.Schema = schema
//
//	}
//
//}
