package response

import (
	"strconv"

	"github.com/aeralia/http_server/response"
	"github.com/aeralia/openapi/compiler/encoder"
	"github.com/aeralia/openapi/compiler/resolver"
	"github.com/aeralia/wrapper/wrapper"
	"github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Std[Res any] struct {
	response.Response[Res]
	//description string
	//content     map[string]schema.Schema
}

func NewStd[Res any](
	//description string,
	response response.Response[Res],
) *Std[Res] {
	return &Std[Res]{
		//description: description,
		Response: response,
	}
}

//func (receiver *Std[Res]) SetDescription(description string) {
//
//	receiver.description = description
//}

//func (receiver *Std[Res]) Description() string {
//
//	return receiver.description
//}

func (receiver *Std[Res]) ToOpenApi(document *v3.Document, opt *v3.Operation, resolver resolver.Resolver) {

	status := strconv.Itoa(receiver.Status())
	res, ok := opt.Responses.Codes.Get(status)
	if !ok {
		res = &v3.Response{}
		opt.Responses.Codes.Set(status, res)
	}

	openRes, ok := wrapper.Unwraps[Response](receiver.Response)
	if ok {
		res.Description = openRes.Description()
	}

	for _, value := range receiver.Encoders() {

		enc := encoder.NewStruct[Res](value)
		enc.ToOpenApi(document, res, resolver)
	}
}
