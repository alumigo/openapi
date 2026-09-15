package request

import (
	"github.com/alumigo/openapi/transformer/decoder"
)

func RequestFn(param Parameter) error {

	//operation, err := GetOperation(param)
	//if err != nil {
	//	return nil, err
	//}
	//
	//description, ok := wrapper.Unwraps[OpenapiRequest](param.Request)
	//if ok {
	//	operation.Tags = description.Tags()
	//	operation.Summary = description.Summary()
	//	operation.Description = description.Description()
	//}
	for _, d := range param.Request.Decoders() {

		err := param.TransformerDecoder(decoder.DecoderParam{
			Decoder:         d,
			Roots:           param.Roots,
			Document:        param.Document,
			Operation:       param.Operation,
			TransformerType: param.TransformerType,
		})
		if err != nil {
			return err
		}

	}

	return nil
}
