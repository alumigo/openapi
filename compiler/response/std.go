package response

import (
	"strconv"

	"github.com/aeralia/http_server/response"
	"github.com/aeralia/openapi/compiler/encoder"
	"github.com/aeralia/openapi/compiler/resolver"
	"github.com/aeralia/openapi/compiler/schema"
	"github.com/aeralia/wrapper/wrapper"
	"github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Std[Res any] struct {
	response.Response /*T[Res]*/
	Roots             []string
	Parameter         schema.Parameter
	//description string
	//content     map[string]schema.Bindable
}

func NewStd[Res any](
	//description string,
	response response.Response, /*T[Res]*/
	Roots []string,
	Parameter schema.Parameter,
) *Std[Res] {
	return &Std[Res]{
		//description: description,
		//ResponseT: response,
		Response:  response,
		Roots:     Roots,
		Parameter: Parameter,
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

func (this *Std[Res]) ToOpenApi(document *v3.Document, opt *v3.Operation, resolver resolver.Resolver) {

	status := strconv.Itoa(this.Status())
	res, ok := opt.Responses.Codes.Get(status)
	if !ok {
		res = &v3.Response{}
		opt.Responses.Codes.Set(status, res)
	}

	openRes, ok := wrapper.Unwraps[Response](this.Response)
	if ok {
		res.Description = openRes.Description()
	}

	for _, value := range this.Encoders() {

		enc := encoder.NewStruct[any](value, this.Roots, this.Parameter)
		enc.ToOpenApi(document, res, resolver)
	}
}
