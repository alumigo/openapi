package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Resolvers []Resolver

func (receiver Resolvers) Resolve(t reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	for _, fn := range receiver {

		result, ok := fn(t, sp)
		if ok {
			return result, true
		}
	}

	return nil, false
}
