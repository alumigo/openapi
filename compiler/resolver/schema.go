package resolver

import (
	"reflect"
	"strings"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/samber/lo"
)

type Parameter struct {
	Description string
}

type Schema struct {
	//SchemaValue schema2.Schema
	//Resolver    resolver.Resolver
	//Roots       []string
	//Parameter Parameter
	//document    *v3.Document
	Kind
}

func NewSchema(
//reflection schema2.Schema,
//resolver resolver.Resolver,
//roots []string,
//parameter Parameter,
//document *v3.Document,

) Schema {

	return Schema{
		Kind: NewKind(reflect.Struct),
		//SchemaValue: reflection,
		//Resolver:    resolver,
		//Roots:       roots,
		//Parameter: parameter,
		//document:    document,
	}
}

func (this Schema) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {
		return "", false
	}

	if !this.Supports(param) {
		return "", false
	}

	name := param.Schema.Type().PkgPath() + "/" + param.Schema.Type().Name()
	for _, value := range param.Root {
		name = strings.TrimPrefix(name, value)
	}

	return lo.PascalCase(name), true

	//return param.Resolver.Name(NameParam{
	//	Schema:   param.Schema,
	//	Resolver: param.Resolver,
	//	Root:     param.Root,
	//	Document: param.Document,
	//	//Root:       param.Roots,
	//})
}

func (this Schema) SchemaProxy(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	return base.CreateSchemaProxyRef("#/components/schemas/" + name), true

}

//func (this Bindable) Bindable() (result Bindable) {
//
//	return this.InnerSchema(this.SchemaValue)
//}

//func (this Schema) Schema( /*sc *base.SchemaProxy */ /*propMap *orderedmap.Map[string, *base.SchemaProxy],*/ /*, res Resolver.Resolver*/ ) *base.SchemaProxy {
//
//	//ref := this.SchemaValue.Reflection
//
//	//name := this.Name()
//	//sc, ok := propMap.Get(name)
//	//if !ok {
//	//	sc = base.CreateSchemaProxy(&base.Bindable{})
//	//	propMap.Set(name, sc)
//	//}
//
//	//a, ok := res(ref, sc)
//	//a.Bindable().
//
//	name := this.Name()
//	schemaProxy, ok := this.document.Components.Schemas.Get(name)
//	if !ok {
//		schemaProxy = base.CreateSchemaProxy(&base.Schema{})
//		this.document.Components.Schemas.Set(name, schemaProxy)
//	}
//
//	if len(this.SchemaValue.Fields) > 0 {
//
//		props := schemaProxy.Schema().Properties
//		if props == nil {
//			props = orderedmap.New[string, *base.SchemaProxy]()
//			schemaProxy.Schema().Properties = props
//		}
//
//		this.Properties(props, this.Resolver, this.SchemaValue.Fields)
//	}
//
//	this.Resolver.ApplySchema(resolver.ApplySchemaParam{
//		NameParam: resolver.NameParam{
//			Reflection: this.SchemaValue.Reflection,
//			Resolver:   this.Resolver,
//			Root:       this.Roots,
//		},
//		Schema: schemaProxy,
//	})
//
//	return this.SchemaProxy()
//
//	//sc.Schema(schemaProxy)
//
//	//propMap.Set("name", base.CreateSchemaProxy(&base.Bindable{
//	//	Type: []string{"string"},
//	//	//Example: &yaml.Node{Value: "ghost"},
//	//}))
//
//	//ref := definition.Bindable
//	//
//	//result.Pointer = definition.Pointer
//	//result.Value = ref
//	//result.Type = this.Component
//	//
//	//result.Name = ref.PkgPath() + "/" + ref.Name()
//	//result.Children = make(map[string]Bindable, len(definition.Fields))
//	//
//	//for key, children := range definition.Fields {
//	//	result.Children[key] = this.InnerSchema(children)
//	//}
//	////if definition.item != nil {
//	////	schema := this.InnerSchema(*definition.item)
//	////	result.item = &schema
//	////}
//	//
//	//return result
//
//	//return name
//
//}

//func (thiss Schema) Supports(NameParam) bool {
//
//	return true
//}

//func (thiss Schema) ApplySchema(ApplySchemaParam) {
//
//}

func (thiss Schema) Schema(param NameParam) (*base.SchemaProxy, bool) {

	if !thiss.Supports(param) {
		return nil, false
	}

	name, ok := thiss.Name(param)
	if !ok {
		return nil, false
	}
	//return thiss.SchemaProxy(param)
	schemaProxy, ok := param.Document.Components.Schemas.Get(name)
	if !ok {
		schemaProxy = base.CreateSchemaProxy(&base.Schema{})
		param.Document.Components.Schemas.Set(name, schemaProxy)
	}
	//return thiss.SchemaProxy(param)
	//param.Document.Components.Schemas.Set(name, schemaProxy)
	Str, ok := param.Schema.(node.StructNode)
	if ok {
		_ = Str
		//for _, exported := range Str.FieldsAndAssignedKey(false) {
		//
		//}
		props := schemaProxy.Schema().Properties
		if props == nil {
			props = orderedmap.New[string, *base.SchemaProxy]()
			schemaProxy.Schema().Properties = props
		}

		Properties(Str, param, props)
		//thiss.Properties(props, param.Resolver, param, Str /*,Str.FieldsAndAssignedKey(false).ToNode()*/)

	}
	//if len(param.Schema.Fields) > 0 {
	//
	//	props := schemaProxy.Schema().Properties
	//	if props == nil {
	//		props = orderedmap.New[string, *base.SchemaProxy]()
	//		schemaProxy.Schema().Properties = props
	//	}
	//
	//	thiss.Properties(props, param.Resolver, param, param.Schema.Fields)
	//}

	//param.Resolver.Schema(NameParam{
	//	//Reflection: param.Schema.Reflection,
	//	Schema:   param.Schema,
	//	Resolver: param.Resolver,
	//	Root:     param.Root,
	//	Document: param.Document,
	//	//Root:       param.Roots,
	//
	//})

	//param.Resolver.ApplySchema(ApplySchemaParam{
	//	NameParam: NameParam{
	//		//Reflection: param.Schema.Reflection,
	//		Schema:   param.Schema,
	//		Resolver: param.Resolver,
	//		Root:     param.Root,
	//		//Root:       param.Roots,
	//	},
	//	Schema: schemaProxy,
	//})

	return thiss.SchemaProxy(param)

	//sc.Schema(schemaProxy)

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

func (this Schema) Properties(
	om *orderedmap.Map[string, *base.SchemaProxy],
	res Resolver,
	param NameParam,
	Str node.StructNode,
) {

	for _, schema := range Str.Fields(true) {

		//if len(schema.Fields) > 0 {
		//
		//	//prop, ok := om.Get(key)
		//	//if !ok {
		//	//	prop = base.CreateSchemaProxy(&base.Schema{})
		//	//	om.Set(key, prop)
		//	//}
		//	s := NewSchema(this.Parameter)
		//	sp := s.Schema(param)
		//	om.Set(key, sp)
		//
		//} else {

		//if !ok {
		//	prop = base.CreateSchemaProxy(&base.Schema{})
		//	om.Set(key, prop)
		//}

		SSchema, ok := res.Schema(NameParam{
			Schema:   schema.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		})
		if !ok {
			return
		}
		if SSchema != nil {
			//meta.NewMetasFromAny(schema.Metadata()).Call(SSchema.Schema())
			for _, key := range schema.Names() {
				om.Set(key, SSchema)
			}
		}

		//apiSchema := prop.Schema()
		//
		//if apiSchema == nil {
		//	continue
		//}
		//
		//if description, Ok := schema.ComposeMetadata[this.Parameter.Description]; Ok {
		//	apiSchema.Description = description
		//}
		//}
	}

	return
}

//
//func (this Schema) Properties2(om *orderedmap.Map[string, *base.SchemaProxy], res resolver.Resolver, fields map[string]schema2.Schema) {
//
//	for key, schema := range fields {
//
//		if len(schema.Fields) > 0 {
//
//			//prop, ok := om.Get(key)
//			//if !ok {
//			//	prop = base.CreateSchemaProxy(&base.Schema{})
//			//	om.Set(key, prop)
//			//}
//			s := NewSchema(schema, res, this.Roots, this.Parameter, this.document)
//			sp := s.Schema()
//			om.Set(key, sp)
//
//		} else {
//
//			prop, ok := om.Get(key)
//			if !ok {
//				prop = base.CreateSchemaProxy(&base.Schema{})
//				om.Set(key, prop)
//			}
//
//			res.ApplySchema(resolver.ApplySchemaParam{
//				NameParam: resolver.NameParam{
//					Reflection: schema.Reflection,
//					Resolver:   this.Resolver,
//					Root:       this.Roots,
//				},
//				Schema: prop,
//			})
//
//			apiSchema := prop.Schema()
//
//			if apiSchema == nil {
//				continue
//			}
//
//			if description, Ok := schema.ComposeMetadata[this.Parameter.Description]; Ok {
//				apiSchema.Description = description
//			}
//		}
//	}
//}
