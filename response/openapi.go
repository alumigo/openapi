package response

import "github.com/alumigo/http_server/response"

type OpenapiField struct {
	Description string
}
type Openapi[Req any] struct {
	Field OpenapiField
	response.Response[Req]
}

func NewOpenapi[Req any](
	description string,
	response response.Response[Req],
) *Openapi[Req] {

	return &Openapi[Req]{
		Field: OpenapiField{
			Description: description,
		},
		Response: response,
	}
}

func (this *Openapi[Req]) Unwrap() any {

	return this.Response
}

func (this *Openapi[Req]) Description() string {

	return this.Field.Description
}
