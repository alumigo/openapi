package transaction

import (
	"bytes"
	_ "embed"
	"html/template"
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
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

	return /*transaction.NewToAny[struct{}, []byte](*/ transaction.NewTransaction[struct{}, []byte](
		request.NewRequest(http.MethodGet, opt.PathApi, function.Constant[struct{}](struct{}{}), nil),
		response.NewStdParam(200,
			factory.NewStatic(buffer.Bytes()),
			encoder.EncodersT[[]byte]{
				encoder.NewString[[]byte]([]contenttype.MediaType{contenttype.NewMediaType("text/html; charset=utf-8")}),
			}, /*,
			nil*/),
		nil,
		//handler.Passthru,
	), /*)*/ nil
}

func Html(title string, pathApi string, path string, template string) (transaction.Transaction, error) {

	return HtmlOpt(HtmlOptions{
		Title:    title,
		Path:     path,
		PathApi:  pathApi,
		Template: template,
	})
}
