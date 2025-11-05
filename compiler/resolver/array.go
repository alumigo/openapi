package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

func Array(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return KindFn(p, sp, []reflect.Kind{reflect.Array}, func(schema *base.Schema) {

		schema.Type = []string{"array"}
		schema.MaxItems = lo.ToPtr(int64(p.Len()))

	})

}
