package response

import (
	"strconv"

	"github.com/aeralia/openapi/response"
	"github.com/aeralia/wrapper/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

func Openapi(param Parameter) error {

	status := strconv.Itoa(param.Response.Status())
	res, ok := param.Operation.Responses.Codes.Get(status)
	if !ok {
		res = &v3.Response{}
		param.Operation.Responses.Codes.Set(status, res)
	}

	openRes, ok := wrapper.Unwraps[response.Response](param.Response)
	if ok {
		res.Description = openRes.Description()
	}

	return nil
}
