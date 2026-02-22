package transaction

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction/handler"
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

func HtmlOpt(opt HtmlOptions) (transaction.Transaction, error) {

	parsed, err := template.New("template").Parse(opt.Template)
	if err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	err = parsed.Execute(buffer, opt)
	if err != nil {
		return nil, err
	}

	return transaction.NewTransaction[struct{}, []byte](
		request.NewRequest(http.MethodGet, opt.PathApi, function.Constant[struct{}](struct{}{})),
		response.NewStdParam(200,
			function.Constant(buffer.Bytes()),
			encoder.NewString[[]byte]([]contenttype.MediaType{contenttype.NewMediaType("text/html; charset=utf-8")}),
		),
		handler.Noop[struct{}, []byte],
	), nil
}

func Html(title string, pathApi string, path string, template string) (transaction.Transaction, error) {

	return HtmlOpt(HtmlOptions{
		Title:    title,
		Path:     path,
		PathApi:  pathApi,
		Template: template,
	})
}
