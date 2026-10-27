package decoder

import (
	"strings"

	"github.com/alumigo/openapi/transformer/schema"
	baseSchema "github.com/alumigo/schema"
	"github.com/alumigo/wrapper"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

func Parameter(in string, param TransformerParameter) error {

	for decoder := range param.Decoder.IterateAny {

		shema, ok := wrapper.Unwraps[baseSchema.SchemaContainer](decoder)
		if !ok {
			continue
		}

		concreteSchema := shema.Schema().ConcreteNode()

		name := schema.Name(param.NameRoots, in, concreteSchema)
		//schemaProxyParam, _ := param.Document.Components.Schemas.Get(strings.TrimPrefix(result.GetReference(), "#/components/schemas/"))
		schemaProxyParam, _ := param.Document.Components.Schemas.Get("#/components/schemas/" + name)

		result, ok2 := schema.SchemasAll(schema.NameParam{
			Schema:   concreteSchema,
			Document: param.Document,
			Root:     param.NameRoots,
			Suffix:   in,
			Resolver: param.TransformerType,
		}, param.TransformerType, schemaProxyParam)
		if !ok2 {
			continue
		}
		schemaProxy, ok3 := param.Document.Components.Schemas.Get(strings.TrimPrefix(result.GetReference(), "#/components/schemas/"))
		if !ok3 {
			continue
		}

		for key, sp := range schemaProxy.Schema().Properties.FromNewest() {

			priorityParam := &v3.Parameter{
				Name:   key,
				In:     in,
				Schema: sp,
			}

			param.Operation.Parameters = append(param.Operation.Parameters, priorityParam)
		}
	}

	return nil

}
