package schema

import (
	"github.com/alumigo/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type Schema interface {
	Schema(NameParam, *base.SchemaProxy) (*base.SchemaProxy, bool)
	Supports(rt NameParam) bool
}

type NameParam struct {
	Resolver []Schema
	Root     []string
	Suffix   string

	Schema   schema.Schema
	Document *v3.Document
	Mime     string
}
