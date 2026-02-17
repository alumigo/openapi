package resolver

import (
	"github.com/aeralia/reflection/node"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func Properties(
	Struct node.StructNode,
	param NameParam,
	destination *orderedmap.Map[string, *base.SchemaProxy],
) {

	for _, field := range Struct.Fields(true) {

		SchemaProxy, ok := param.Resolver.Schema(NameParam{
			Schema:   field.Element(),
			Resolver: param.Resolver,
			Root:     param.Root,
			Document: param.Document,
		})
		if ok && SchemaProxy != nil {

			for _, key := range field.Names() {

				destination.Set(key, SchemaProxy)
			}
		}
	}

	return
}
