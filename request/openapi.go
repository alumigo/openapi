package request

//
//import (
//	"github.com/alumigo/openapi/request"
//	"github.com/alumigo/wrapper"
//)
//
//func Openapi(param Parameter) error {
//
//	description, ok := wrapper.Unwraps[request.OpenapiRequest](param.Request)
//	if ok {
//		operation := param.Operation
//		operation.Tags = description.Tags()
//		operation.Summary = description.Summary()
//		operation.Description = description.Description()
//	}
//
//	return nil
//}
