package transaction

import transaction2 "github.com/alumigo/http_server/transaction"

type StandardExpectedErrors[Req any, Res any] struct {
	transaction2.Transaction[Req, Res]
	Error []error
}

func NewStandardExpectedErrors[Req any, Res any](
	transaction transaction2.Transaction[Req, Res],
	errors []error,
) *StandardExpectedErrors[Req, Res] {
	return &StandardExpectedErrors[Req, Res]{
		Transaction: transaction,
		Error:       errors,
	}
}

func (this *StandardExpectedErrors[Req, Res]) Unwrap() any {

	return this.Transaction
}

func (this *StandardExpectedErrors[Req, Res]) Errors() []error {

	return this.Error
}
