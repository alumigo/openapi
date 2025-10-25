package path

import (
	"github.com/aeralia/openapi/request"
)

// Path
//
//	-----------path------method
type Path map[string]map[string]openapi_request.openapi_request
