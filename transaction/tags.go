package transaction

import (
	"github.com/alumigo/wrapper"
)

type OpenapiTags interface {
	Tags() []string
}

func Tags(param Parameter) error {

	description, ok := wrapper.Unwraps[OpenapiTags](param.Transaction)
	if ok {
		param.Operation.Tags = description.Tags()
	}

	return nil
}
