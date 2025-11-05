package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Resolver func(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool)
