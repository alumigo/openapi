package openapi

import (
	"strings"

	"github.com/alumigo/http_server/transaction"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

func GetOperation(
	document *v3.Document,
	request transaction.TransactionAny,
) (*v3.Operation, error) {

	path := request.Path()

	pathItem, ok := document.Paths.PathItems.Get(path)
	if !ok {
		pathItem = &v3.PathItem{}
		document.Paths.PathItems.Set(path, pathItem)
	}

	var operationPtr **v3.Operation

	switch strings.ToUpper(request.Method()) {
	case "GET":
		operationPtr = &pathItem.Get
	case "PUT":
		operationPtr = &pathItem.Put
	case "POST":
		operationPtr = &pathItem.Post
	case "DELETE":
		operationPtr = &pathItem.Delete
	case "OPTIONS":
		operationPtr = &pathItem.Options
	case "HEAD":
		operationPtr = &pathItem.Head
	case "PATCH":
		operationPtr = &pathItem.Patch
	case "TRACE":
		operationPtr = &pathItem.Trace
	default:
		operationPtr = &pathItem.Get
	}

	if *operationPtr == nil {

		*operationPtr = &v3.Operation{
			RequestBody: &v3.RequestBody{
				Content: orderedmap.New[string, *v3.MediaType](),
			},
			Responses: &v3.Responses{
				Codes: orderedmap.New[string, *v3.Response](),
			},
		}
	}

	return *operationPtr, nil

}
