package transaction

import (
	_ "embed"
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction/handler"
	template2 "github.com/alumigo/openapi/http_server/transaction/template"
	"github.com/elnormous/contenttype"
)

func Html(
	title string,
	pathApi string,
	pathYaml string,
	template template2.RemoteTemplate,
) (transaction.TransactionAny, error) {

	remote := &template2.Remote{
		Title:    title,
		Path:     pathYaml,
		Template: template,
	}

	parsed, err := remote.Render()
	if err != nil {
		return nil, err
	}

	return transaction.NewStandard[struct{}, []byte](
		200,
		http.MethodGet,
		pathApi,
		//request.NewStandard(http.MethodGet, pathApi,
		function.Constant[struct{}](struct{}{}), decoder.NewNoop[struct{}](),
		//),
		//response.NewStandard(200,
		function.Constant(parsed.Bytes()),
		encoder.NewString[[]byte]([]contenttype.MediaType{contenttype.NewMediaType("text/html; charset=utf-8")}),
		//),
		handler.Noop[struct{}, []byte, any],
	), nil
}
