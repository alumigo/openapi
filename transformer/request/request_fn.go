package request

import (
	"github.com/alumigo/openapi/transformer/decoder"
)

func RequestFn(param Parameter) error {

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
