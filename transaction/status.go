package transaction

//import (
//	"strconv"
//
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//)
//
//func Status(param Parameter) error {
//
//	status := strconv.Itoa(int(param.Transaction.Status()))
//	res, ok := param.Operation.Responses.Codes.Get(status)
//	if !ok {
//		res = &v3.Response{}
//		param.Operation.Responses.Codes.Set(status, res)
//	}
//
//	return nil
//}
