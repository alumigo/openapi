package response

//import (
//	"strconv"
//
//	"github.com/alumigo/openapi/response"
//	"github.com/alumigo/wrapper"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//)
//
//func Openapi(param Parameter) error {
//
//	status := strconv.Itoa(int(param.Status))
//	res, ok := param.Operation.Responses.Codes.Get(status)
//	if !ok {
//		res = &v3.Response{}
//		param.Operation.Responses.Codes.Set(status, res)
//	}
//
//	openRes, ok := wrapper.Unwraps[response.Response](param.Response)
//	if ok {
//		res.Description = openRes.Description()
//	}
//
//	return nil
//}
