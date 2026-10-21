package transaction

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction/handler"
	"github.com/elnormous/contenttype"
)

//go:embed template/stoplight.tpl
var HtmlTemplateStoplight string

//go:embed template/redoc.tpl
var HtmlTemplateRedoc string

type HtmlOptions struct {
	Title    string
	Path     string
	PathApi  string
	Template string
}

func HtmlOpt(opt HtmlOptions) (transaction.TransactionAny, error) {

	parsed, err := template.New("template").Parse(opt.Template)
	if err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	err = parsed.Execute(buffer, opt)
	if err != nil {
		return nil, err
	}

	return transaction.NewStandard[struct{}, []byte](
		request.NewStandard(http.MethodGet, opt.PathApi, function.Constant[struct{}](struct{}{}), decoder.NewNoop[struct{}]()),
		response.NewStandard(200,
			function.Constant(buffer.Bytes()),
			encoder.NewString[[]byte]([]contenttype.MediaType{contenttype.NewMediaType("text/html; charset=utf-8")}),
		),
		handler.Noop[struct{}, []byte],
	), nil
}

func Html(title string, pathApi string, path string, template string) (transaction.TransactionAny, error) {

	return HtmlOpt(HtmlOptions{
		Title:    title,
		Path:     path,
		PathApi:  pathApi,
		Template: template,
	})
}
