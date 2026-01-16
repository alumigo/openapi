package request

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/openapi/compiler/decoder"
	"github.com/aeralia/openapi/compiler/resolver"
	"github.com/aeralia/openapi/compiler/schema"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Compiler[Req any] struct {
	request.RequestT[Req]
	Parameter schema.Parameter
	Roots     []string
}

func NewCompiler[Req any](
	request request.RequestT[Req],
	Roots []string,
	Parameter schema.Parameter,
) *Compiler[Req] {
	return &Compiler[Req]{
		RequestT:  request,
		Roots:     Roots,
		Parameter: Parameter,
	}
}

func (receiver *Compiler[Req]) Unwrap() any {

	return receiver.RequestT
}

func (receiver *Compiler[Req]) ToOpenApi(document *v3.Document, res resolver.Resolver) *v3.Operation {

	path := receiver.Path()

	pathItem, ok := document.Paths.PathItems.Get(path)
	if !ok {
		pathItem = &v3.PathItem{}
		document.Paths.PathItems.Set(path, pathItem)
	}

	operation := &v3.Operation{
		RequestBody: &v3.RequestBody{
			Content: orderedmap.New[string, *v3.MediaType](),
		},
		Responses: &v3.Responses{
			Codes: orderedmap.New[string, *v3.Response](),
		},
	}

	description, ok := wrapper.Unwraps[Request](receiver.RequestT)
	if ok {
		operation.Tags = description.Tags()
		operation.Summary = description.Summary()
		operation.Description = description.Description()
	}

	switch receiver.Method() {
	case "GET", "Get", "get":
		pathItem.Get = operation
	case "PUT", "Put", "put":
		pathItem.Put = operation
	case "POST", "Post", "post":
		pathItem.Post = operation
	case "DELETE", "Delete", "delete":
		pathItem.Delete = operation
	case "OPTIONS", "Options", "options":
		pathItem.Options = operation
	case "HEAD", "Head", "head":
		pathItem.Head = operation
	case "PATCH", "Patch", "patch":
		pathItem.Patch = operation
	case "TRACE", "Trace", "trace":
		pathItem.Trace = operation
	default:
		pathItem.Get = operation
	}

	for _, d := range receiver.RequestT.DecodersT() {

		dec := decoder.NewStruct(d, receiver.Roots, receiver.Parameter)
		dec.ToOpenApi(document, operation, res)

	}

	return operation

}
