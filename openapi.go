package openapi

import (
	"strconv"

	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction_error"
	"github.com/alumigo/openapi/decoder"
	encoder2 "github.com/alumigo/openapi/encoder"
	"github.com/alumigo/openapi/schema"
	transaction2 "github.com/alumigo/openapi/transaction"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Openapi struct {
	*v3.Document
	Schema       []schema.Schema
	ErrorHandler []transaction_error.TransactionErrorAny
	Roots        []string
	//TransformerRequest  request.Request
	//TransformerResponse response.Response
	TransformerTransaction transaction2.Transaction
	TransformerDecoder     decoder.Transformer
	TransformerEncoder     encoder2.Transformer
}

func NewOpenapi(
	info *base.Info,
	res []schema.Schema,
	errorHandler []transaction_error.TransactionErrorAny,
	roots []string,
	//RequestTransformer request.Request,
	//ResponseTransformer response.Response,
	TransformerTransaction transaction2.Transaction,
	DecoderTransformer decoder.Transformer,
	EncoderTransformer encoder2.Transformer,
) *Openapi {

	result := &Openapi{
		ErrorHandler: errorHandler,
		Roots:        roots,
		Schema:       res,
		//TransformerRequest:  RequestTransformer,
		//TransformerResponse: ResponseTransformer,
		TransformerTransaction: TransformerTransaction,
		TransformerDecoder:     DecoderTransformer,
		TransformerEncoder:     EncoderTransformer,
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

func (this *Openapi) AddTransaction(trx transaction.TransactionAny) error {

	operation, err := GetOperation(this.Document, trx /*.RequestAny()*/)
	if err != nil {
		return err
	}

	status := strconv.Itoa(int(trx.Status()))
	res, ok := operation.Responses.Codes.Get(status)
	if !ok {
		res = &v3.Response{}
		operation.Responses.Codes.Set(status, res)
	}

	if this.TransformerTransaction != nil {

		err = this.TransformerTransaction(transaction2.Parameter{
			Transaction: trx,
			Roots:       this.Roots,
			Operation:   operation,
			Document:    this.Document,
			Response:    res,
		})
		if err != nil {
			return err
		}
	}

	for d := range trx.DecoderAny().IterateAny {

		err = this.TransformerDecoder(decoder.TransformerParameter{
			Decoder:         d,
			NameRoots:       this.Roots,
			Document:        this.Document,
			Operation:       operation,
			TransformerType: this.Schema,
		})
		if err != nil {
			return err
		}
	}

	//err = this.TransformerRequest(request.Parameter{
	//	Operation: operation,
	//	//Request:            trx.RequestAny(),
	//	Decoder:            trx.DecoderAny(),
	//	NameRoots:          this.Roots,
	//	Document:           this.Document,
	//	TransformerType:    this.Schema,
	//	TransformerDecoder: this.TransformerDecoder,
	//})
	//if err != nil {
	//
	//	return err
	//}

	//res, ok := operation.Responses.Codes.Get(status)
	//if !ok {
	//	res = &v3.Response{}
	//	operation.Responses.Codes.Set(status, res)
	//}
	for value := range trx.EncoderAny().IterateAny {

		err = this.TransformerEncoder(encoder2.TransformerParameter{
			Encoder:           value,
			Roots:             this.Roots,
			Document:          this.Document,
			Operation:         operation,
			TransformerSchema: this.Schema,
			Response:          res,
		})
		if err != nil {
			return err
		}

	}

	//err = this.TransformerResponse(response.Parameter{
	//	//Request:            trx.RequestAny(),
	//	//Response:           trx.ResponseAny(),
	//	Status:             trx.Status(),
	//	Encoder:            trx.EncoderAny(),
	//	Roots:              this.Roots,
	//	Operation:          operation,
	//	Document:           this.Document,
	//	TransformerType:    this.Schema,
	//	TransformerEncoder: this.TransformerEncoder,
	//	TransformerDecoder: this.TransformerDecoder,
	//})
	//if err != nil {
	//	return err
	//}

	return nil
}
