package schema

import (
	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Schema interface {
	//Name(NameParam) (string, bool)
	Schema(NameParam, *base.SchemaProxy) (*base.SchemaProxy, bool)
	Supports(rt NameParam) bool
}

type NameParam struct {
	Resolver []Schema
	Root     []string

	Schema   node.Node
	Document *v3.Document
}

//type ApplySchemaParam struct {
//	NameParam
//	Schema *base.SchemaProxyRef
//}
