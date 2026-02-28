package decoder

import (
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type DecoderTransformer func(DecoderParam) error

type DecoderParam struct {
	Decoder         decoder.Decoder
	Roots           []string
	Document        *v3.Document
	Operation       *v3.Operation
	TransformerType []schema.Schema
}
