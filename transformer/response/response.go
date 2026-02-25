package response

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/openapi/transformer/decoder"
	"github.com/aeralia/openapi/transformer/encoder"
	"github.com/aeralia/openapi/transformer/schema"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Response func(Parameter) error

type Parameter struct {
	Request            request.Request
	Response           response.Response
	Roots              []string
	Operation          *v3.Operation
	Document           *v3.Document
	TransformerType    schema.Resolver
	TransformerDecoder decoder.DecoderTransformer
	TransformerEncoder encoder.EncoderTransformer
}
