package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func Boolean(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return Kind(p, sp, "boolean", reflect.Bool)

}
