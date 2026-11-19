package decoder

import (
	"github.com/alumigo/http_server/component"
)

func StructFn(param TransformerParameter) (err error) {

	//for _, decoder := range param.Decoder {

	source := param.Decoder.Component()

	//for _, source := range sources {

	//param.Decoder = param.Decoder

	switch source {
	case component.Body:
		err = SchemaBody(param)
	case component.Query:
		err = Parameter("query", param)
	case component.Header:
		err = Parameter("header", param)
	case component.Path:
		err = Parameter("path", param)
	}

	if err != nil {
		return err
	}
	//}
	//}
	return nil
}
