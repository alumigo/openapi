package transaction

type ExpectedErrors /*[StdRequest any, TransformerSchema any]*/ interface {
	Errors() []error
}

//type Transformer struct {
//	Request  request.RequestTransformer
//	Response response.ResponseTransformer
//	Decoder  decoder.DecoderTransformer
//	Encoder  encoder.EncoderTransformer
//}
