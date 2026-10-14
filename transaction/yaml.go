package transaction

import (
	"net/http"

	function2 "github.com/IBM/fp-go/function"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction/handler"
	"github.com/elnormous/contenttype"
)

func Yaml(path string, https *Openapi) transaction.Transaction {

	return /*transaction.NewToAny[struct{}, []byte](*/ transaction.NewStandard[struct{}, []byte](
		request.NewStandard[struct{}](
			http.MethodGet,
			path,
			function2.Constant[struct{}](struct{}{}),
			decoder.NewNoop[struct{}](),
		),
		response.NewDefaultParam[[]byte](
			200,
			function2.Constant[[]byte](function.ReturnOrPanic(https.Render())),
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
