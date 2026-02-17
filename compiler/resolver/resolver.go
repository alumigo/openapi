package resolver

import (
	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

//type Resolver3 func(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool)

type Resolver interface {
	//Supports(NameParam) bool
	Name(NameParam) (string, bool)
	//ApplySchema(ApplySchemaParam)
	Schema(NameParam) (*base.SchemaProxy, bool)
}

type NameParam struct {
	//Reflection reflect.Type
	Resolver Resolver
	Root     []string

	Schema   node.Node
	Document *v3.Document
}

type ApplySchemaParam struct {
	NameParam
	Schema *base.SchemaProxy
}
