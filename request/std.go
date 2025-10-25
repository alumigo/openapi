package request

import (
	"github.com/aeralia/http_server/request"
)

type Std[Req any] struct {
	request.Request[Req]
	tags        []string
	summary     string
	description string
}

func NewStd[Req any](
	summary string,
	description string,
	tags []string,
	request request.Request[Req],
) *Std[Req] {
	return &Std[Req]{
		Request:     request,
		tags:        tags,
		summary:     summary,
		description: description,
	}
}

func (receiver *Std[Req]) Unwrap() any {

	return receiver.Request
}

func (receiver *Std[Req]) Tags() []string {

	return receiver.tags
}

func (receiver *Std[Req]) Summary() string {

	return receiver.summary
}

func (receiver *Std[Req]) Description() string {

	return receiver.description
}
