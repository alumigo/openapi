package transaction

import (
	"github.com/alumigo/http_server/transaction"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Transaction func(Parameter) error

type Parameter struct {
	Transaction transaction.TransactionAny
	Roots       []string
	Operation   *v3.Operation
	Document    *v3.Document
	Response    *v3.Response
}
