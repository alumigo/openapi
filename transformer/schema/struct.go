package schema

import (
	"reflect"
	"strings"

	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/samber/lo"
)

type Struct struct {
	ComposeTypeKind
}

func NewStruct() Struct {

	return Struct{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Struct,
		},
	}
}

func (this Struct) Name(param NameParam) (string, bool) {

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

}

func (this Struct) SchemaProxyRef(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	return base.CreateSchemaProxyRef("#/components/schemas/" + name), true

}
func (this Struct) SchemaProxy(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	schemaProxy, ok := param.Document.Components.Schemas.Get(name)
	if !ok {
		schemaProxy = base.CreateSchemaProxy(&base.Schema{})
		param.Document.Components.Schemas.Set(name, schemaProxy)
	}

	return schemaProxy, true

}
func (this Struct) SchemaProxyProperties(param NameParam) (*orderedmap.Map[string, *base.SchemaProxy], bool) {

	schemaProxy, ok := this.SchemaProxy(param)
	if !ok {
		return nil, false
	}

	props := schemaProxy.Schema().Properties
	if props == nil {
		props = orderedmap.New[string, *base.SchemaProxy]()
		schemaProxy.Schema().Properties = props
	}

	return props, true
}

func (thiss Struct) Schema(param NameParam, p *base.SchemaProxy) (*base.SchemaProxy, bool) {

	if !thiss.Supports(param) {
		return nil, false
	}

	// check if handler by other
	if p != nil {
		//sc := p.Schema()
		//if len(sc.Type) > 0 {
		return nil, false
		//}
	}

	//name, ok := thiss.Name(param)
	//if !ok {
	//	return nil, false
	//}

	var ok bool
	p, ok = thiss.SchemaProxyRef(param)
	if !ok {
		return p, false
	}

	//return thiss.SchemaProxyRef(param)
	//schemaProxy, ok := param.Document.Components.Schemas.Get(name)
	//if !ok {
	//	schemaProxy = base.CreateSchemaProxy(&base.Schema{})
	//	param.Document.Components.Schemas.Set(name, schemaProxy)
	//}

	props, ok := thiss.SchemaProxyProperties(param)
	if !ok {
		return nil, true
	}
	//return thiss.SchemaProxyRef(param)
	//param.Document.Components.Schemas.Set(name, schemaProxy)
	Str := param.Schema.(node.StructNode)
	//if ok {
	//_ = Str
	//for _, exported := range Str.FieldsAndAssignedKey(false) {
	//
	//}
	//props := schemaProxy.Schema().Properties
	//if props == nil {
	//	props = orderedmap.New[string, *base.SchemaProxy]()
	//	schemaProxy.Schema().Properties = props
	//}

	for _, field := range Str.Fields(true) {

		Param := NameParam{
			Schema:   field.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		}

		for _, key := range field.Names() {

			value, _ := props.Get(key)
			//fmt.Println(key)
			value, ok = SchemasAll(Param, param.Resolver, value)
			if !ok {
				continue
			}

			props.Set(key, value)
		}
	}

	//for _, value := range PropertiesMap(Str, param) {
	//	props.Set(value.Key, value.Value)
	//}
	//thiss.Properties(props, param.Schema, param, Str /*,Str.FieldsAndAssignedKey(false).ToNode()*/)

	//}

	return p, true

}

func (this Struct) Properties(
	om *orderedmap.Map[string, *base.SchemaProxy],
	res Schema,
	param NameParam,
	Str node.StructNode,
) {

	for _, schema := range Str.Fields(true) {

		SSchema, ok := res.Schema(NameParam{
			Schema:   schema.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		}, nil)
		if !ok {
			return
		}
		if SSchema != nil {
			for _, key := range schema.Names() {
				om.Set(key, SSchema)
			}
		}

		//apiSchema := prop.Struct()
		//
		//if apiSchema == nil {
		//	continue
		//}
		//
		//if description, Ok := schema.ComposeMetadata[this.Parameter.StructDescription]; Ok {
		//	apiSchema.StructDescription = description
		//}
		//}
	}

	return
}

//
//func (this Struct) Properties2(om *orderedmap.Map[string, *base.SchemaProxyRef], res resolver.Schema, fields map[string]schema2.Struct) {
//
//	for key, schema := range fields {
//
//		if len(schema.Fields) > 0 {
//
//			//prop, ok := om.Get(key)
//			//if !ok {
//			//	prop = base.CreateSchemaProxy(&base.Struct{})
//			//	om.Set(key, prop)
//			//}
//			s := NewStruct(schema, res, this.Roots, this.Parameter, this.document)
//			sp := s.Struct()
//			om.Set(key, sp)
//
//		} else {
//
//			prop, ok := om.Get(key)
//			if !ok {
//				prop = base.CreateSchemaProxy(&base.Struct{})
//				om.Set(key, prop)
//			}
//
//			res.ApplySchema(resolver.ApplySchemaParam{
//				NameParam: resolver.NameParam{
//					Reflection: schema.Reflection,
//					Schema:   this.Schema,
//					Root:       this.Roots,
//				},
//				Struct: prop,
//			})
//
//			apiSchema := prop.Struct()
//
//			if apiSchema == nil {
//				continue
//			}
//
//			if description, Ok := schema.ComposeMetadata[this.Parameter.StructDescription]; Ok {
//				apiSchema.StructDescription = description
//			}
//		}
//	}
//}
