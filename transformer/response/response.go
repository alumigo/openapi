package response

import (
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/openapi/transformer/decoder"
	"github.com/alumigo/openapi/transformer/encoder"
	"github.com/alumigo/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Response func(Parameter) error

type Parameter struct {
	Request            request.RequestAny
	Response           response.ResponseAny
	Roots              []string
	Operation          *v3.Operation
	Document           *v3.Document
	TransformerType    []schema.Schema
	TransformerDecoder decoder.DecoderTransformer
	TransformerEncoder encoder.EncoderTransformer
}
