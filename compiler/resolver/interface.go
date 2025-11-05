package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

func Interface(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	return Kind(p, sp, "object", reflect.Interface)

}
