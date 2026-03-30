package transaction

import (
	"errors"

	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction_error"
	"github.com/aeralia/openapi/transformer/decoder"
	encoder2 "github.com/aeralia/openapi/transformer/encoder"
	"github.com/aeralia/openapi/transformer/request"
	"github.com/aeralia/openapi/transformer/response"
	"github.com/aeralia/openapi/transformer/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Openapi struct {
	*v3.Document
	Schema       []schema.Schema
	ErrorHandler []transaction_error.TransactionError
	Roots        []string
	//SchemaParameter     schema.Parameter
	TransformerRequest  request.Request
	TransformerResponse response.Response
	TransformerDecoder  decoder.DecoderTransformer
	TransformerEncoder  encoder2.EncoderTransformer
}

func NewTransaction(
	info *base.Info,
	res []schema.Schema,
	errorHandler []transaction_error.TransactionError,
	roots []string,
	//schemaParameter schema.Parameter,
	RequestTransformer request.Request,
	ResponseTransformer response.Response,
	DecoderTransformer decoder.DecoderTransformer,
	EncoderTransformer encoder2.EncoderTransformer,
) *Openapi {

	result := &Openapi{
		//SchemaParameter:     schemaParameter,
		ErrorHandler:        errorHandler,
		Roots:               roots,
		Schema:              res,
		TransformerRequest:  RequestTransformer,
		TransformerResponse: ResponseTransformer,
		TransformerDecoder:  DecoderTransformer,
		TransformerEncoder:  EncoderTransformer,
		Document: &v3.Document{
			Version: "3.0.0",
			Info:    info,
			Paths: &v3.Paths{
				PathItems: orderedmap.New[string, *v3.PathItem](),
			},
			Components: &v3.Components{
				Schemas: orderedmap.New[string, *base.SchemaProxy](),
			},
		},
	}

	return result
}

func (this *Openapi) Openapi() *v3.Document {

	return this.Document
}

func (this *Openapi) AddTransaction(trx transaction.Transaction) error {

	operation, err := GetOperation(this.Document, trx.Request())
	if err != nil {
		return err
	}

	err = this.TransformerRequest(request.Parameter{
		Operation:          operation,
		Request:            trx.Request(),
		Roots:              this.Roots,
		Document:           this.Document,
		TransformerType:    this.Schema,
		TransformerDecoder: this.TransformerDecoder,
	})
	if err != nil {
		// TODO ERROR
		return errors.New("invalid transaction")
	}
	//req := request.NewCompiler(trx.Request(), this.Roots, this.SchemaParameter)
	//operation := req.ToOpenApi(this.Document, this.Schema)

	err = this.TransformerResponse(response.Parameter{
		Request:            trx.Request(),
		Response:           trx.Response(),
		Roots:              this.Roots,
		Operation:          operation,
		Document:           this.Document,
		TransformerType:    this.Schema,
		TransformerEncoder: this.TransformerEncoder,
		TransformerDecoder: this.TransformerDecoder,
	})
	if err != nil {
		// TODO ERROR
		return errors.New("invalid transaction")
	}

	// TODO implement expected error
	//withError, ok := trx.(ExpectedErrors)
	//if ok {
	//	rs := httptest.NewRecorder()
	//
	//	rq, err := http.NewRequest(http.MethodGet, "/", nil)
	//	if err != nil {
	//		return err
	//	}
	//
	//	for _, expectedErr := range withError.Errors() {
	//
	//		for _, handler := range this.ErrorHandler {
	//			resultErr := handler.Handle(rq, rs, expectedErr)
	//			if resultErr == nil {
	//				eRes := response.NewStd[any](handler.Response(), this.Roots, this.SchemaParameter)
	//				eRes.ToOpenApi(this.Document, operation, this.Schema)
	//			}
	//		}
	//	}
	//}
	// TODO implement expected error: END

	return nil
}
