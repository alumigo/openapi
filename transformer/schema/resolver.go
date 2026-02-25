package schema

import (
	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Resolver interface {
	Name(NameParam) (string, bool)
	Schema(NameParam) (*base.SchemaProxy, bool)
}

type NameParam struct {
	Resolver Resolver
	Root     []string

	Schema   node.Node
	Document *v3.Document
}

type ApplySchemaParam struct {
	NameParam
	Schema *base.SchemaProxy
}
