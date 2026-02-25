package response

//
//import (
//	"strconv"
//
//	"github.com/aeralia/http_server/response"
//	"github.com/aeralia/openapi/encoder"
//	"github.com/aeralia/openapi/resolver"
//	"github.com/aeralia/wrapper/wrapper"
//	"github.com/pb33f/libopenapi/datamodel/high/v3"
//)
//
//type Std[TransformerSchema any] struct {
//	response.Response /*T[TransformerSchema]*/
//	Roots             []string
//	Parameter         resolver.Parameter
//	//description string
//	//content     map[string]schema.Bindable
//}
//
//func NewStd[TransformerSchema any](
//	//description string,
//	response response.Response, /*T[TransformerSchema]*/
//	Roots []string,
//	Parameter resolver.Parameter,
//) *Std[TransformerSchema] {
//	return &Std[TransformerSchema]{
//		//description: description,
//		//ResponseT: response,
//		Response:  response,
//		Roots:     Roots,
//		Parameter: Parameter,
//	}
//}
//
////func (receiver *Std[TransformerSchema]) SetDescription(description string) {
////
////	receiver.description = description
////}
//
////func (receiver *Std[TransformerSchema]) Description() string {
////
////	return receiver.description
////}
//
//func (this *Std[TransformerSchema]) ToOpenApi(document *v3.Document, opt *v3.Operation, resolver resolver.Resolver) {
//
//	status := strconv.Itoa(this.Status())
//	res, ok := opt.Responses.Codes.Get(status)
//	if !ok {
//		res = &v3.Response{}
//		opt.Responses.Codes.Set(status, res)
//	}
//
//	openRes, ok := wrapper.Unwraps[Response](this.Response)
//	if ok {
//		res.Description = openRes.Description()
//	}
//
//	for _, value := range this.Encoder() {
//
//		//continue
//		//enc := encoder.NewBody[any](value, this.Roots, this.Parameter)
//		enc := encoder.NewBody()
//		enc.ToOpenApi(encoder.Parameter{
//			Document: document,
//			Response: res,
//			TransformerEncoder:  value,
//			Resolver: resolver,
//			Roots:    this.Roots,
//		})
//	}
//
//}
