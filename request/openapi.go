package request

import "github.com/alumigo/http_server/request"

type OpenapiField struct {
	Tags        []string
	Summary     string
	Description string
}
type Openapi[Req any] struct {
	Field OpenapiField
	request.RequestT[Req]
}

func NewOpenapi[Req any](
	tags []string,
	summary string,
	description string,
	request request.RequestT[Req],
) *Openapi[Req] {

	return &Openapi[Req]{
		Field: OpenapiField{
			Tags:        tags,
			Summary:     summary,
			Description: description,
		},
		RequestT: request,
	}
}

func (this *Openapi[Req]) Unwrap() any {

	return this.RequestT
}

func (this *Openapi[Req]) Tags() []string {

	return this.Field.Tags
}

func (this *Openapi[Req]) Summary() string {

	return this.Field.Summary
}

func (this *Openapi[Req]) Description() string {

	return this.Field.Description
}
