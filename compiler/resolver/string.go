package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func String(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return Kind(p, sp, "string", reflect.String)

}
