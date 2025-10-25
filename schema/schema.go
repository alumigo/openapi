package schema

import (
	"github.com/aeralia/http_server/component"
	"reflect"
)

type Schema struct {
	Pointer  bool
	Value    reflect.Type
	Name     string
	Type     component.Component
	Children map[string]Schema
	Item     *Schema
}
