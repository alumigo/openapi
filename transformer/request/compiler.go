package request

//
//import (
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/openapi/decoder"
//	"github.com/aeralia/openapi/resolver"
//	"github.com/aeralia/wrapper/wrapper"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//)
//
//type Compiler struct {
//	request.Request
//	Parameter resolver.Parameter
//	Roots     []string
//}
//
//func NewCompiler(
//	request request.Request,
//	Roots []string,
//	Parameter resolver.Parameter,
//) *Compiler {
//	return &Compiler{
//		Request:   request,
//		Roots:     Roots,
//		Parameter: Parameter,
//	}
//}
//
//func (receiver *Compiler) Unwrap() any {
//
//	return receiver.Request
//}
//
//func (receiver *Compiler) ToOpenApi(document *v3.Document, res resolver.Resolver) *v3.Operation {
//
//	path := receiver.Path()
//
//	pathItem, ok := document.Paths.PathItems.Get(path)
//	if !ok {
//		pathItem = &v3.PathItem{}
//		document.Paths.PathItems.Set(path, pathItem)
//	}
//
//	operation := &v3.Operation{
//		RequestBody: &v3.RequestBody{
//			Content: orderedmap.New[string, *v3.MediaType](),
//		},
//		Responses: &v3.Responses{
//			Codes: orderedmap.New[string, *v3.Response](),
//		},
//	}
//
//	description, ok := wrapper.Unwraps[OpenapiRequest](receiver.Request)
//	if ok {
//		operation.Tags = description.Tags()
//		operation.Summary = description.Summary()
//		operation.Description = description.Description()
//	}
//
//	switch receiver.Method() {
//	case "GET", "Get", "get":
//		pathItem.Get = operation
//	case "PUT", "Put", "put":
//		pathItem.Put = operation
//	case "POST", "Post", "post":
//		pathItem.Post = operation
//	case "DELETE", "Delete", "delete":
//		pathItem.Delete = operation
//	case "OPTIONS", "Options", "options":
//		pathItem.Options = operation
//	case "HEAD", "Head", "head":
//		pathItem.Head = operation
//	case "PATCH", "Patch", "patch":
//		pathItem.Patch = operation
//	case "TRACE", "Trace", "trace":
//		pathItem.Trace = operation
//	default:
//		pathItem.Get = operation
//	}
//
//	for _, d := range receiver.Request.Decoders() {
//
//		dec := decoder.NewStruct(d, receiver.Roots)
//		dec.ToOpenApi(document, operation, res)
//
//	}
//
//	return operation
//
//}
