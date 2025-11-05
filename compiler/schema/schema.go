package schema

import (
	"github.com/aeralia/openapi/compiler/resolver"
	schema2 "github.com/aeralia/value/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Schema struct {
	SchemaValue schema2.Schema
}

func NewSchema(
	reflection schema2.Schema,

) Schema {

	return Schema{
		SchemaValue: reflection,
	}
}

func (this Schema) Name() string {

	ref := this.SchemaValue.Reflection
	return ref.PkgPath() + "." + ref.Name()
}

//func (this Schema) Schema() (result Schema) {
//
//	return this.InnerSchema(this.SchemaValue)
//}

func (this Schema) Schema(sc *base.SchemaProxy /*propMap *orderedmap.Map[string, *base.SchemaProxy],*/, res resolver.Resolver) {

	ref := this.SchemaValue.Reflection

	//name := this.Name()
	//sc, ok := propMap.Get(name)
	//if !ok {
	//	sc = base.CreateSchemaProxy(&base.Schema{})
	//	propMap.Set(name, sc)
	//}

	res(ref, sc)

	if this.SchemaValue.Fields != nil {

		props := sc.Schema().Properties
		if props == nil {
			props = orderedmap.New[string, *base.SchemaProxy]()
			sc.Schema().Properties = props
		}

		this.Properties(props, res, this.SchemaValue.Fields)
	}

	//propMap.Set("name", base.CreateSchemaProxy(&base.Schema{
	//	Type: []string{"string"},
	//	//Example: &yaml.Node{Value: "ghost"},
	//}))

	//ref := definition.Schema
	//
	//result.Pointer = definition.Pointer
	//result.Value = ref
	//result.Type = this.Component
	//
	//result.Name = ref.PkgPath() + "/" + ref.Name()
	//result.Children = make(map[string]Schema, len(definition.Fields))
	//
	//for key, children := range definition.Fields {
	//	result.Children[key] = this.InnerSchema(children)
	//}
	////if definition.Item != nil {
	////	schema := this.InnerSchema(*definition.Item)
	////	result.Item = &schema
	////}
	//
	//return result

	//return name

}

func (this Schema) Properties(om *orderedmap.Map[string, *base.SchemaProxy], res resolver.Resolver, fields map[string]schema2.Schema) {

	for key, schema := range fields {

		prop, ok := om.Get(key)
		if !ok {
			prop = base.CreateSchemaProxy(&base.Schema{})
			om.Set(key, prop)
		}

		res(schema.Reflection, prop)
	}
}
