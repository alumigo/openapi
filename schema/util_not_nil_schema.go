package schema

import "github.com/pb33f/libopenapi/datamodel/high/base"

func UtilNotNilSchema(result *base.SchemaProxy) *base.SchemaProxy {

	if result == nil {

		return base.CreateSchemaProxy(&base.Schema{})
	}

	return result
}
