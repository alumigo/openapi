package encoder

import (
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type EncoderTransformer func(EncoderParam) error

type EncoderParam struct {
	Encoder           encoder.Encoder
	Roots             []string
	Document          *v3.Document
	Operation         *v3.Operation
	TransformerSchema []schema.Schema
	Response          *v3.Response
}
