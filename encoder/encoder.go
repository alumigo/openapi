package encoder

import (
	openapi_schema "github.com/aeralia/openapi/schema"
)

type Encoder interface {
	Header() openapi_schema.Schema
	Body() openapi_schema.Schema
}
