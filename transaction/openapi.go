package transaction

import transaction2 "github.com/aeralia/http_server/transaction"

type Openapi[Req any, Res any] struct {
	tags        []string
	summary     string
	description string
	transaction2.TransactionT[Req, Res]
}

func NewOpenapi[Req any, Res any](
	summary string,
	tags []string,
	description string,
	transaction transaction2.TransactionT[Req, Res],
) *Openapi[Req, Res] {
	return &Openapi[Req, Res]{
		tags:         tags,
		summary:      summary,
		description:  description,
		TransactionT: transaction,
	}
}
