package schema

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

func UtilAppendType(schema *base.Schema, Type string) *base.Schema {

	schema.Type = lo.Uniq(append(schema.Type, Type))
	return schema
}
