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

func Json(path string, https *Openapi) transaction.TransactionAny {

	return transaction.NewStandard[struct{}, []byte](
		request.NewStandard[struct{}](
			http.MethodGet,
			path,
			function2.Constant[struct{}](struct{}{}),
			decoder.NewNoop[struct{}](),
		),
		response.NewStandard[[]byte](
			200,
			function2.Constant[[]byte](function.ReturnOrPanic(https.RenderJSON("\t"))),
			encoder.NewString[[]byte]([]contenttype.MediaType{
				contenttype.NewMediaType("application/json; charset=utf-8"),
			}),
		),
		handler.Noop[struct{}, []byte, any],
	)
}
