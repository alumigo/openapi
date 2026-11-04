package transaction

import (
	"github.com/alumigo/wrapper"
)

type OpenapiDescription interface {
	Description() string
}

func Description(param Parameter) error {

	description, ok := wrapper.Unwraps[OpenapiDescription](param.Transaction)
	if ok {
		param.Operation.Description = description.Description()
	}

	return nil
}
