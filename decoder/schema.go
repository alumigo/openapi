package decoder

import (
	openapi_schema "github.com/aeralia/openapi/schema"
)

type Decoder interface {
	Schema() openapi_schema.Schema
}

type Compilable interface {
}
