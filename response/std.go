package response

import (
	"github.com/aeralia/http_server/response"
)

type Std[Res any] struct {
	response.ResponseT[Res]
	description string
	//content     map[string]schema.Bindable
}

func NewStd[Res any](
	description string,
	response response.ResponseT[Res],
) *Std[Res] {
	return &Std[Res]{
		description: description,
		ResponseT:   response,
	}
}

func (receiver *Std[Res]) SetDescription(description string) {

	receiver.description = description
}

func (receiver *Std[Res]) Description() string {

	return receiver.description
}
