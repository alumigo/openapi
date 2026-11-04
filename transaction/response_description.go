package transaction

import (
	"github.com/alumigo/wrapper"
)

type OpenapiResponseDescription interface {
	ResponseDescription() string
}

func ResponseDescription(param Parameter) error {

	instance, ok := wrapper.Unwraps[OpenapiResponseDescription](param.Transaction)
	if ok {
		param.Response.Description = instance.ResponseDescription()
	}

	return nil
}
