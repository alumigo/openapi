package encoder

import (
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Transformer func(TransformerParameter) error

type TransformerParameter struct {
	Encoder           encoder.EncoderAny
	Roots             []string
	Document          *v3.Document
	Operation         *v3.Operation
	TransformerSchema []schema.Schema
	Response          *v3.Response
}
