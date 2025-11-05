package transaction

import transaction2 "github.com/aeralia/http_server/transaction"

type Transaction[Req any, Res any] struct {
	tags        []string
	summary     string
	description string
	transaction2.Transaction[Req, Res]
}

func NewOpenapi[Req any, Res any](
	summary string,
	tags []string,
	description string,
	transaction transaction2.Transaction[Req, Res],
) *Transaction[Req, Res] {
	return &Transaction[Req, Res]{
		tags:        tags,
		summary:     summary,
		description: description,
		Exchange:    transaction,
	}
}

func (this *Transaction[Req, Res]) ToOpenApi() {

}
