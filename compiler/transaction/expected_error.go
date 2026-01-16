package transaction

import transaction2 "github.com/aeralia/http_server/transaction"

type StdExpectedErrors[Req any, Res any] struct {
	transaction2.TransactionT[Req, Res]
	Error []error
}

func NewStdExpectedErrors[Req any, Res any](
	transaction transaction2.TransactionT[Req, Res],
	errors []error,
) *StdExpectedErrors[Req, Res] {
	return &StdExpectedErrors[Req, Res]{
		TransactionT: transaction,
		Error:        errors,
	}
}

func (this *StdExpectedErrors[Req, Res]) Unwrap() any {

	return this.TransactionT
}

func (this *StdExpectedErrors[Req, Res]) Errors() []error {

	return this.Error
}
