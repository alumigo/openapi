package transaction

import "github.com/alumigo/http_server/transaction"

type TransactionWrap[Req, Res any] struct {
	transaction.Transaction[Req, Res]

	tags                []string
	summary             string
	description         string
	responseDescription string
}

func NewTransactionWrapDefault[Req, Res any](
	transaction transaction.Transaction[Req, Res],
) *TransactionWrap[Req, Res] {

	return NewTransactionWrap[Req, Res](nil, "", "", "", transaction)
}

func NewTransactionWrap[Req, Res any](
	tags []string,
	summary string,
	description string,
	responseDescription string,
	transaction transaction.Transaction[Req, Res],
) *TransactionWrap[Req, Res] {

	this := &TransactionWrap[Req, Res]{}
	this.SetTransaction(transaction)
	this.SetTags(tags)
	this.SetSummary(summary)
	this.SetDescription(description)
	this.SetResponseDescription(responseDescription)

	return this
}

func (this *TransactionWrap[Req, Res]) GetTransaction() transaction.Transaction[Req, Res] {

	return this.Transaction
}

func (this *TransactionWrap[Req, Res]) SetTransaction(transaction transaction.Transaction[Req, Res]) {

	this.Transaction = transaction
}

func (this *TransactionWrap[Req, Res]) Unwrap() any {

	return this.Transaction
}

func (this *TransactionWrap[Req, Res]) ResponseDescription() string {
	return this.responseDescription
}

func (this *TransactionWrap[Req, Res]) SetResponseDescription(responseDescription string) {
	this.responseDescription = responseDescription
}

func (this *TransactionWrap[Req, Res]) Description() string {
	return this.description
}

func (this *TransactionWrap[Req, Res]) SetDescription(description string) {
	this.description = description
}

func (this *TransactionWrap[Req, Res]) Summary() string {
	return this.summary
}

func (this *TransactionWrap[Req, Res]) SetSummary(summary string) {
	this.summary = summary
}

func (this *TransactionWrap[Req, Res]) Tags() []string {
	return this.tags
}

func (this *TransactionWrap[Req, Res]) SetTags(tags []string) {
	this.tags = tags
}
