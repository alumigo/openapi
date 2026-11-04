package transaction

import (
	"net/http"

	function2 "github.com/IBM/fp-go/function"
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction/handler"
	"github.com/alumigo/openapi"
	"github.com/elnormous/contenttype"
)

func Yaml(path string, https *openapi.Openapi) transaction.TransactionAny {

	return transaction.NewStandard(
		200,
		http.MethodGet,
		path,
		//request.NewStandard[struct{}](
		//	http.MethodGet,
		//	path,
		function2.Constant[struct{}](struct{}{}),
		decoder.NewNoop[struct{}](),
		//),
		//response.NewStandard[[]byte](
		//	200,
		function2.Constant[[]byte](function.ReturnOrPanic(https.Render())),
		encoder.NewString[[]byte]([]contenttype.MediaType{
			contenttype.NewMediaType("application/yaml; charset=utf-8"),
		}),
		//),
		handler.Noop[struct{}, []byte, any],
	)
}
