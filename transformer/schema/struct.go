package schema

import (
	"reflect"
	"strings"

	"github.com/alumigo/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/samber/lo"
)

type Struct struct {
	ComposeTypeKind
}

func NewStruct() *Struct {

	return &Struct{
		ComposeTypeKind: ComposeTypeKind{
			kind: reflect.Struct,
		},
	}
}

func (this *Struct) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {
		return "", false
	}

	name := param.Schema.Type().PkgPath() + "/" + param.Schema.Type().Name()
	for _, value := range param.Root {
		name = strings.TrimPrefix(name, value)
	}

	return lo.PascalCase(name) + lo.PascalCase(param.Suffix), true

}

func (this *Struct) SchemaProxyRef(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	return base.CreateSchemaProxyRef("#/components/schemas/" + name), true

}
func (this *Struct) SchemaProxy(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	schemaProxy, ok := param.Document.Components.Schemas.Get(name)
	if !ok {
		schemaProxy = base.CreateSchemaProxy(&base.Schema{})
	}

	return schemaProxy, true

}
func (this *Struct) SchemaProxyProperties(param NameParam) (*base.SchemaProxy, *orderedmap.Map[string, *base.SchemaProxy], bool) {

	schemaProxy, ok := this.SchemaProxy(param)
	if !ok {
		return nil, nil, false
	}

	props := schemaProxy.Schema().Properties
	if props == nil {
		props = orderedmap.New[string, *base.SchemaProxy]()
		schemaProxy.Schema().Properties = props
	}

	return schemaProxy, props, true
}

func (this *Struct) Schema(param NameParam, p *base.SchemaProxy) (*base.SchemaProxy, bool) {

	if !this.Supports(param) {
		return nil, false
	}

	// check if handler by other
	if p != nil {

		return nil, false
	}

	var ok bool
	p, ok = this.SchemaProxyRef(param)
	if !ok {
		return p, false
	}

	schemaProxy, props, ok := this.SchemaProxyProperties(param)
	if !ok {
		return nil, false
	}
	Str := param.Schema.(schema.StructSchema)
	isSet := false

	for _, field := range Str.Fields(true) {

		Param := NameParam{
			Schema:   field.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Suffix:   param.Suffix,
			Document: param.Document,
		}

		for _, key := range field.Names() {

			value, _ := props.Get(key)
			value, ok = SchemasAll(Param, param.Resolver, value)
			if !ok {
				continue
			}
			isSet = true
			props.Set(key, value)
		}
	}

	if isSet {
		name, ok3 := this.Name(param)
		if ok3 {
			param.Document.Components.Schemas.Set(name, schemaProxy)
			return p, true
		}
	}
	return nil, false

}
