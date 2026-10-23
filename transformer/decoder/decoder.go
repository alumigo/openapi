package decoder

import (
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Transformer func(TransformerParameter) error

type TransformerParameter struct {
	Decoder   decoder.DecoderAny
	NameRoots []string

	Document        *v3.Document
	Operation       *v3.Operation
	TransformerType []schema.Schema
}
