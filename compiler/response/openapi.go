package response

import "github.com/aeralia/http_server/response"

type OpenapiField struct {
	Description string
}
type Openapi[Req any] struct {
	Field OpenapiField
	response.ResponseT[Req]
}

func NewOpenapi[Req any](
	description string,
	response response.ResponseT[Req],
) *Openapi[Req] {

	return &Openapi[Req]{
		Field: OpenapiField{
			Description: description,
		},
		ResponseT: response,
	}
}

func (this *Openapi[Req]) Unwrap() any {

	return this.ResponseT
}

func (this *Openapi[Req]) Description() string {

	return this.Field.Description
}

//
//import (
//	"github.com/aeralia/http_server/response"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//)
//
//type Std[Req any] struct {
//	response.ResponseT[Req]
//	tags        []string
//	summary     string
//	description string
//}
//
//func NewStdR[Req any](
//	summary string,
//	description string,
//	tags []string,
//	response response.ResponseT[Req],
//) *Std[Req] {
//	return &Std[Req]{
//		ResponseT:     response,
//		tags:        tags,
//		summary:     summary,
//		description: description,
//	}
//}
//
//func (receiver *Std[Req]) Unwrap() any {
//
//	return receiver.ResponseT
//}
//
//func (receiver *Std[Req]) Tags() []string {
//
//	return receiver.tags
//}
//
//func (receiver *Std[Req]) Summary() string {
//
//	return receiver.summary
//}
//
//func (receiver *Std[Req]) Description() string {
//
//	return receiver.description
//}
//
//func (receiver *Std[Req]) ToOpenApi(pathItem orderedmap.Map[string, *v3.PathItem]) *v3.Operation {
//
//	path := receiver.Path()
//
//	item, ok := pathItem.Get(path)
//	if !ok {
//		item = &v3.PathItem{}
//		pathItem.Set(path, item)
//	}
//
//	operation := &v3.Operation{
//		Tags:        receiver.tags,
//		Summary:     receiver.summary,
//		Description: receiver.description,
//		ResponseBody: &v3.ResponseBody{
//			Content: orderedmap.New[string, *v3.MediaType](),
//		},
//		Responses: &v3.Responses{
//			Codes: orderedmap.New[string, *v3.ResponseT](),
//		},
//	}
//
//	switch receiver.Method() {
//	case "GET", "Get", "get":
//		item.Get = operation
//	case "PUT", "Put", "put":
//		item.Put = operation
//	case "POST", "Post", "post":
//		item.Post = operation
//	case "DELETE", "Delete", "delete":
//		item.Delete = operation
//	case "OPTIONS", "Options", "options":
//		item.Options = operation
//	case "HEAD", "Head", "head":
//		item.Head = operation
//	case "PATCH", "Patch", "patch":
//		item.Patch = operation
//	case "TRACE", "Trace", "trace":
//		item.Trace = operation
//	default:
//		item.Get = operation
//	}
//}
