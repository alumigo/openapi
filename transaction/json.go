package transaction

import (
	"net/http"

	function2 "github.com/IBM/fp-go/function"
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/openapi/compiler/openapi"
	"github.com/elnormous/contenttype"
)

func Json(path string, https *openapi.Openapi) transaction.Transaction /*T[any, any]*/ {

	return /*transaction.NewToAny[struct{}, []byte](*/ transaction.NewTransaction[struct{}, []byte](
		request.NewRequest[struct{}](
			http.MethodGet,
			path,
			function2.Constant[struct{}](struct{}{}),
			nil,
		),
		response.NewStdParam[[]byte](
			200,
			factory.NewStatic[[]byte](function.OrPanic(https.RenderJSON("\t"))),
			encoder.EncodersT[[]byte]{
				encoder.NewString[[]byte]([]contenttype.MediaType{
					contenttype.NewMediaType("application/json; charset=utf-8"),
				}),
			},
			//[]error{
			//	&url.ErrorT{},
			//},
		),
		nil,
		//handler.Passthru,
		//handler.Handlers([]handler.HandlerT[struct{}, []byte]{
		//	func(ctx context.Context, req struct{}, res []byte) ([]byte, error) {
		//		return https.RenderJSON("\t")
		//	},
		//}),
	) /*)*/
}
