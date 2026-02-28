package schema

import (
	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/samber/lo"
)

func Properties(
	Struct node.StructNode,
	param NameParam,
	destination *orderedmap.Map[string, *base.SchemaProxy],
) {

	for _, field := range Struct.Fields(true) {

		Param := NameParam{
			Schema:   field.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		}

		SchemaProxy, ok := SchemasAll(Param, param.Resolver, nil)
		if ok && SchemaProxy != nil {

			for _, key := range field.Names() {

				destination.Set(key, SchemaProxy)
			}
		}
	}

	return
}

func PropertiesMap(
	Struct node.StructNode,
	param NameParam,
) (result []lo.Entry[string, *base.SchemaProxy]) {

	//maps := make(map[string]*base.SchemaProxy)

	for _, field := range Struct.Fields(true) {

		Param := NameParam{
			Schema:   field.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		}

		SchemaProxy, ok := SchemasAll(Param, param.Resolver, nil)
		if ok && SchemaProxy != nil {

			for _, key := range field.Names() {

				result = append(result, lo.Entry[string, *base.SchemaProxy]{
					Key:   key,
					Value: SchemaProxy,
				})
			}
		}
	}

	return result
}
