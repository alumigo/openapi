package transaction

import (
	"net/http"

	function2 "github.com/IBM/fp-go/function"
	"github.com/aeralia/function/function"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction/handler"
	"github.com/aeralia/openapi/compiler/openapi"
	"github.com/elnormous/contenttype"
)

func Yaml(path string, https *openapi.Openapi) transaction.Transaction {

	return /*transaction.NewToAny[struct{}, []byte](*/ transaction.NewTransaction[struct{}, []byte](
		request.NewRequest[struct{}](
			http.MethodGet,
			path,
			function2.Constant[struct{}](struct{}{}),
		),
		response.NewStdParam[[]byte](
			200,
			function2.Constant[[]byte](function.OrPanic(https.Render())),
			//encoder.EncodersT[[]byte]{
			encoder.NewString[[]byte]([]contenttype.MediaType{
				contenttype.NewMediaType("application/yaml; charset=utf-8"),
			}),
			//},
			//[]error{
			//	&url.ErrorT{},
			//},
		),
		handler.Noop[struct{}, []byte],
		//handler.Passthru,
		//handler.Handlers([]handler.HandlerT[struct{}, []byte]{
		//	func(ctx context.Context, req struct{}, res []byte) ([]byte, error) {
		//		return https.Render()
		//	},
		//}),
	) /*)*/
}
