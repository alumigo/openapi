package transaction

import transaction2 "github.com/alumigo/http_server/transaction"

type StdExpectedErrors[Req any, Res any] struct {
	transaction2.Transaction[Req, Res]
	Error []error
}

func NewStdExpectedErrors[Req any, Res any](
	transaction transaction2.Transaction[Req, Res],
	errors []error,
) *StdExpectedErrors[Req, Res] {
	return &StdExpectedErrors[Req, Res]{
		Transaction: transaction,
		Error:       errors,
	}
}

func (this *StdExpectedErrors[Req, Res]) Unwrap() any {

	return this.Transaction
}

func (this *StdExpectedErrors[Req, Res]) Errors() []error {

	return this.Error
}
