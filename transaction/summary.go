package transaction

import (
	"github.com/alumigo/wrapper"
)

type OpenapiSummary interface {
	Summary() string
}

func Summary(param Parameter) error {

	description, ok := wrapper.Unwraps[OpenapiSummary](param.Transaction)
	if ok {
		param.Operation.Summary = description.Summary()
	}

	return nil
}
