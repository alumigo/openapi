package schema

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/reflection/container"
	container2 "github.com/aeralia/value/container"
)

type Reflection struct {
	container.Assign
	component.Component
}

func NewReflection(
	reflection container.Assign,
	Type component.Component,

) Reflection {
	return Reflection{
		Assign:    reflection,
		Component: Type,
	}
}

func (this Reflection) Schema() (result Schema) {

	return this.InnerSchema(this.Assign.Definition())
}

func (this Reflection) InnerSchema(definition container2.Definition) (result Schema) {

	ref := definition.Reflection

	result.Pointer = definition.Pointer
	result.Value = ref
	result.Type = this.Component

	result.Name = ref.PkgPath() + "/" + ref.Name()
	result.Children = make(map[string]Schema, len(definition.Children))

	for key, children := range definition.Children {
		result.Children[key] = this.InnerSchema(children)
	}
	//if definition.Item != nil {
	//	schema := this.InnerSchema(*definition.Item)
	//	result.Item = &schema
	//}

	return result

}
