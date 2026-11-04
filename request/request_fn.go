package request

//import (
//	"github.com/alumigo/openapi/transformer/decoder"
//)
//
//func RequestFn(param Parameter) error {
//
//	for d := range param.Decoder.IterateAny {
//
//		err := param.TransformerDecoder(decoder.TransformerParameter{
//			Decoder:         d,
//			NameRoots:       param.NameRoots,
//			Document:        param.Document,
//			Operation:       param.Operation,
//			TransformerType: param.TransformerType,
//		})
//		if err != nil {
//			return err
//		}
//	}
//
//	return nil
//
//}
