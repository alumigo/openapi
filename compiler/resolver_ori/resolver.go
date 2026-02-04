package resolver_ori

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//type Resolver3 func(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool)

type Resolver interface {
	Supports(reflect.Type) bool
	Name(NameParam) string
	ApplySchema(ApplySchemaParam)
}

type NameParam struct {
	Reflection reflect.Type
	Resolver   Resolver
	Root       []string
}

type ApplySchemaParam struct {
	NameParam
	Schema *base.SchemaProxy
}
