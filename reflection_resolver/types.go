package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

type Resolvers []Resolver

func (receiver Resolvers) Resolve(t reflect.Type) *base.Schema {

	for _, fn := range receiver {

		result := fn(t)
		if result != nil {
			return result
		}
	}

	return nil
}
