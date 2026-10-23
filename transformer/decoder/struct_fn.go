package decoder

import (
	"github.com/alumigo/http_server/component"
)

func StructFn(param TransformerParameter) error {

	for decoder := range param.Decoder.IterateAny {

		sources := decoder.Components()

		for _, source := range sources {

			param.Decoder = decoder

			switch source {
			case component.Body:
				return SchemaBody(param)
			case component.Query:
				return Parameter("query", param)
			case component.Header:
				return Parameter("header", param)
			case component.Path:
				return Parameter("path", param)
			}
		}
	}
	return nil
}
