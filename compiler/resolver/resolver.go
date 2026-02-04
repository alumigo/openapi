package resolver

import (
	"reflect"

	schema2 "github.com/aeralia/value/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

//type Resolver3 func(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool)

type Resolver interface {
	Supports(reflect.Type) bool
	Name(NameParam) string
	//ApplySchema(ApplySchemaParam)
	Schema(NameParam) *base.SchemaProxy
}

type NameParam struct {
	//Reflection reflect.Type
	Resolver Resolver
	Root     []string

	Schema   schema2.Schema
	Document *v3.Document
}

type ApplySchemaParam struct {
	NameParam
	Schema *base.SchemaProxy
}
