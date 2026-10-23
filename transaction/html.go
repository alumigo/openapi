package transaction

import (
	_ "embed"
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction/handler"
	template2 "github.com/alumigo/openapi/transaction/template"
	"github.com/elnormous/contenttype"
)

func Html(title string, pathApi string, path string, template template2.RemoteTemplate) (transaction.TransactionAny, error) {

	return HtmlOption(&template2.Remote{
		Title:    title,
		Path:     path,
		PathApi:  pathApi,
		Template: template,
	})
}

func HtmlOption(opt *template2.Remote) (transaction.TransactionAny, error) {

	parsed, err := opt.Render()
	if err != nil {
		return nil, err
	}

	return transaction.NewStandard[struct{}, []byte](
		request.NewStandard(http.MethodGet, opt.PathApi, function.Constant[struct{}](struct{}{}), decoder.NewNoop[struct{}]()),
		response.NewStandard(200,
			function.Constant(parsed.Bytes()),
			encoder.NewString[[]byte]([]contenttype.MediaType{contenttype.NewMediaType("text/html; charset=utf-8")}),
		),
		handler.Noop[struct{}, []byte],
	), nil
}
