package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func Struct(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return Kind(p, sp, "object", reflect.Struct)

}
