package transaction

import (
	"github.com/alumigo/http_server/transaction"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Transaction func(Parameter) error

type Parameter struct {
	Transaction transaction.TransactionAny
	//Encoder     encoder2.EncoderAny
	Roots     []string
	Operation *v3.Operation
	Document  *v3.Document
	Response  *v3.Response
}

//func Openapi(param Parameter) error {
//
//	status := strconv.Itoa(int(param.Transaction.Status()))
//	res, ok := param.Operation.Responses.Codes.Get(status)
//	if !ok {
//		res = &v3.Response{}
//		param.Operation.Responses.Codes.Set(status, res)
//	}
//
//	openRes, ok := wrapper.Unwraps[response.Response](param.Response)
//	if ok {
//		res.Description = openRes.Description()
//	}
//
//	return nil
//}
