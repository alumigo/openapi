package response

//
//import (
//	"strconv"
//
//	"github.com/alumigo/openapi/transformer/encoder"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//)
//
//func Encoder(param Parameter) error {
//
//	status := strconv.Itoa(int(param.Status))
//	res, ok := param.Operation.Responses.Codes.Get(status)
//	if !ok {
//		res = &v3.Response{}
//		param.Operation.Responses.Codes.Set(status, res)
//	}
//
//	for value := range param.Encoder.IterateAny {
//
//		err := param.TransformerEncoder(encoder.TransformerParameter{
//			Encoder:           value,
//			Roots:             param.Roots,
//			Document:          param.Document,
//			Operation:         param.Operation,
//			TransformerSchema: param.TransformerType,
//			Response:          res,
//		})
//		if err != nil {
//			return err
//		}
//
//	}
//
//	return nil
//}
