package transaction

import transaction2 "github.com/alumigo/http_server/transaction"

type ExpectedErrorsWrap[Req any, Res any] struct {
	transaction2.Transaction[Req, Res]
	Error []error
}

func NewStandardExpectedErrors[Req any, Res any](
	transaction transaction2.Transaction[Req, Res],
	errors []error,
) *ExpectedErrorsWrap[Req, Res] {
	return &ExpectedErrorsWrap[Req, Res]{
		Transaction: transaction,
		Error:       errors,
	}
}

func (this *ExpectedErrorsWrap[Req, Res]) Unwrap() any {

	return this.Transaction
}

func (this *ExpectedErrorsWrap[Req, Res]) Errors() []error {

	return this.Error
}
