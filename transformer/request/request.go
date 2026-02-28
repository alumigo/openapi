package request

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/openapi/transformer/decoder"
	"github.com/aeralia/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Request func(Parameter) error

type Parameter struct {
	Request            request.Request
	Operation          *v3.Operation
	Roots              []string
	Document           *v3.Document
	TransformerType    []schema.Schema
	TransformerDecoder decoder.DecoderTransformer
}
