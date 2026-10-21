package decoder

import (
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type DecoderTransformer func(DecoderParam) error

type DecoderParam struct {
	Decoder         decoder.DecoderAny
	Roots           []string
	Document        *v3.Document
	Operation       *v3.Operation
	TransformerType []schema.Schema
}
