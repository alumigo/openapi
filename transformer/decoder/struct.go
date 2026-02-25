package decoder

//
//import (
//	"fmt"
//
//	"github.com/aeralia/http_server/component"
//	"github.com/aeralia/http_server/decoder"
//	"github.com/aeralia/openapi/resolver"
//	"github.com/aeralia/reflection/node"
//	"github.com/aeralia/wrapper/wrapper"
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//)
//
//type Struct struct {
//	DecoderT decoder.TransformerDecoder
//	Roots    []string
//}
//
//func NewStruct(
//	TransformerDecoder decoder.TransformerDecoder,
//	Roots []string,
//) *Struct {
//
//	return &Struct{
//		DecoderT: TransformerDecoder,
//		Roots:    Roots,
//	}
//}
//
//func (this *Struct) Unwrap() any {
//
//	return this.DecoderT
//}
//
//func (this *Struct) ToOpenApi(document *v3.Document, operation *v3.Operation, res resolver.Resolver) {
//
//	source := this.DecoderT.Source()
//	switch source {
//	case component.Body:
//		this.toOpenApiBody(document, operation, res)
//	case component.Query:
//	case component.Header:
//		this.toOpenApiParam(source, document, operation, res)
//	}
//
//}
//
//func (this *Struct) toOpenApiParam(Type component.Component, document *v3.Document, operation *v3.Operation, res resolver.Resolver) {
//
//	shema, ok := wrapper.Unwraps[node.SchemaContainer](this.DecoderT)
//	//shema, ok := this.DecoderT.(schema2.SchemaContainer)
//	if !ok {
//		fmt.Println("TODO IMPLEMENT")
//		return
//	}
//
//	//openApiSchema := resolver.NewSchema( /*shema.Schema(), res, this.Roots, */ /*this.Parameter*/ /*, document*/ )
//
//	om := orderedmap.New[string, *base.SchemaProxy]()
//
//	SC := shema.Schema().ConcreteNode()
//	//field := SC.ConcreteNode().(node.StructNode).FieldsAndAssignedKey(true)
//	//field := []any{}
//	//_ = SC
//
//	Str, ok := SC.(node.StructNode)
//
//	if ok {
//
//		param := resolver.NameParam{
//			Schema:   shema.Schema(),
//			Document: document,
//			Root:     this.Roots,
//			Resolver: res,
//		}
//
//		resolver.Properties(Str, param, om)
//		//openApiSchema.Properties(om, res, resolver.NameParam{
//		//	Schema:   shema.Schema(),
//		//	Document: document,
//		//	Root:     this.Roots,
//		//	Resolver: res,
//		//}, Str /*field.ToNode()*/)
//
//		for k, value := range om.FromNewest() {
//
//			param := &v3.Parameter{
//				Name: k,
//				In:   Type.String(),
//				//Description: "the priority of the status",
//				Schema: value,
//				//Extensions:  extMap,
//			}
//
//			//meta.NewMetasFromAny(field[k].Metadata()).Call(param)
//
//			operation.Parameters = append(operation.Parameters, param)
//		}
//	}
//
//	//operation.Parameters
//}
//
//func (this *Struct) toOpenApiBody(document *v3.Document, operation *v3.Operation, res resolver.Resolver) {
//
//	content := operation.RequestBody.Content
//	if content == nil {
//		content = orderedmap.New[string, *v3.MediaType]()
//		operation.RequestBody.Content = content
//	}
//
//	shema, ok := wrapper.Unwraps[node.SchemaContainer](this.DecoderT)
//	//shema, ok := this.DecoderT.(schema2.SchemaContainer)
//	if !ok {
//		fmt.Println("TODO IMPLEMENT")
//		return
//	}
//
//	//openApiSchema := resolver.NewSchema( /*shema.Schema(), res, this.Roots, */ /*this.Parameter*/ /*, document*/ )
//	//_ = openApiSchema
//	contentTypes := this.DecoderT.ContentTypes()
//
//	for _, decoderContentType := range contentTypes {
//
//		mime := decoderContentType.MIME()
//
//		mediaType, ok := content.Get(mime)
//		if !ok {
//			mediaType = &v3.MediaType{}
//			content.Set(mime, mediaType)
//		}
//
//		//name := openApiSchema.Name()
//		SC := shema.Schema().ConcreteNode()
//		_ = SC
//
//		result, ok := res.Schema(resolver.NameParam{
//			Schema:   SC,
//			Document: document,
//			Root:     this.Roots,
//			Resolver: res,
//		})
//
//		if ok {
//			mediaType.Schema = result
//		}
//
//		//componentSchema, ok := document.Components.Schemas.Get(name)
//		//if !ok {
//		//	componentSchema = base.CreateSchemaProxy(&base.Schema{})
//		//	document.Components.Schemas.Set(name, componentSchema)
//		//}
//		//openApiSchema.Schema(componentSchema)
//
//		//
//		//name := openApiSchema.Name()
//		//
//		//mediaType.Schema = openApiSchema.SchemaProxy()
//		//
//		//componentSchema, ok := document.Components.Schemas.Get(name)
//		//if !ok {
//		//	componentSchema = base.CreateSchemaProxy(&base.Schema{})
//		//	document.Components.Schemas.Set(name, componentSchema)
//		//}
//		//openApiSchema.Schema(componentSchema)
//	}
//
//	return
//
//}
