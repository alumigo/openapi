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

func Json(path string, https *openapi.Openapi) transaction.Transaction /*T[any, any]*/ {

	return transaction.NewTransaction[struct{}, []byte](
		request.NewRequest[struct{}](
			http.MethodGet,
			path,
			function2.Constant[struct{}](struct{}{}),
		),
		response.NewStdParam[[]byte](
			200,
			function2.Constant[[]byte](function.OrPanic(https.RenderJSON("\t"))),
			encoder.NewString[[]byte]([]contenttype.MediaType{
				contenttype.NewMediaType("application/json; charset=utf-8"),
			}),
		),
		handler.Noop[struct{}, []byte],
	)
}
