package schema

import (
	"github.com/aeralia/openapi/compiler/resolver"
	schema2 "github.com/aeralia/value/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Parameter struct {
	Description string
}

type Schema struct {
	SchemaValue schema2.Schema
	Resolver    resolver.Resolver
	Roots       []string
	Parameter   Parameter
}

func NewSchema(
	reflection schema2.Schema,
	resolver resolver.Resolver,
	roots []string,
	parameter Parameter,
) Schema {

	return Schema{
		SchemaValue: reflection,
		Resolver:    resolver,
		Roots:       roots,
		Parameter:   parameter,
	}
}

func (this Schema) Name() string {

	return this.Resolver.Name(resolver.NameParam{
		Reflection: this.SchemaValue.Reflection,
		Resolver:   this.Resolver,
		Root:       this.Roots,
	})
}

//func (this Bindable) Bindable() (result Bindable) {
//
//	return this.InnerSchema(this.SchemaValue)
//}

func (this Schema) Schema(sc *base.SchemaProxy /*propMap *orderedmap.Map[string, *base.SchemaProxy],*/ /*, res Resolver.Resolver*/) {

	//ref := this.SchemaValue.Reflection

	//name := this.Name()
	//sc, ok := propMap.Get(name)
	//if !ok {
	//	sc = base.CreateSchemaProxy(&base.Bindable{})
	//	propMap.Set(name, sc)
	//}

	//a, ok := res(ref, sc)
	//a.Bindable().

	this.Resolver.ApplySchema(resolver.ApplySchemaParam{
		NameParam: resolver.NameParam{
			Reflection: this.SchemaValue.Reflection,
			Resolver:   this.Resolver,
			Root:       this.Roots,
		},
		Schema: sc,
	})

	if this.SchemaValue.Fields != nil {

		props := sc.Schema().Properties
		if props == nil {
			props = orderedmap.New[string, *base.SchemaProxy]()
			sc.Schema().Properties = props
		}

		this.Properties(props, this.Resolver, this.SchemaValue.Fields)
	}

	//propMap.Set("name", base.CreateSchemaProxy(&base.Bindable{
	//	Type: []string{"string"},
	//	//Example: &yaml.Node{Value: "ghost"},
	//}))

	//ref := definition.Bindable
	//
	//result.Pointer = definition.Pointer
	//result.Value = ref
	//result.Type = this.Component
	//
	//result.Name = ref.PkgPath() + "/" + ref.Name()
	//result.Children = make(map[string]Bindable, len(definition.Fields))
	//
	//for key, children := range definition.Fields {
	//	result.Children[key] = this.InnerSchema(children)
	//}
	////if definition.item != nil {
	////	schema := this.InnerSchema(*definition.item)
	////	result.item = &schema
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

		res.ApplySchema(resolver.ApplySchemaParam{
			NameParam: resolver.NameParam{
				Reflection: schema.Reflection,
				Resolver:   this.Resolver,
				Root:       this.Roots,
			},
			Schema: prop,
		})

		apiSchema := prop.Schema()

		if apiSchema == nil {
			continue
		}

		if description, Ok := schema.Metadata[this.Parameter.Description]; Ok {
			apiSchema.Description = description
		}
	}
}
