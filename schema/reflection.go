package schema

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/schema"
)

type Reflection struct {
	SchemaValue schema.Schema
	component.Component
}

func NewReflection(
	reflection schema.Schema,
	Type component.Component,

) Reflection {
	return Reflection{
		SchemaValue: reflection,
		Component:   Type,
	}
}

func (this Reflection) Schema() (result Schema) {

	return this.InnerSchema(this.SchemaValue)
}

func (this Reflection) InnerSchema(definition schema.Schema) (result Schema) {

	ref := definition.Reflection

	result.Pointer = definition.Pointer
	result.Value = ref
	result.Type = this.Component

	result.Name = ref.PkgPath() + "/" + ref.Name()
	result.Children = make(map[string]Schema, len(definition.Fields))

	for key, children := range definition.Fields {
		result.Children[key] = this.InnerSchema(children)
	}
	//if definition.item != nil {
	//	schema := this.InnerSchema(*definition.item)
	//	result.item = &schema
	//}

	return result

}
