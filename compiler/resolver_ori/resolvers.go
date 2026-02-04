package resolver_ori

import (
	"reflect"
)

//type Resolvers3 []Resolver3
//
//func (receiver Resolvers3) Resolve(t reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	for _, fn := range receiver {
//
//		result, ok := fn(t, sp)
//		if ok {
//			return result, true
//		}
//	}
//
//	return nil, false
//}

type Resolvers2 []Resolver

func (receiver Resolvers2) Supports(rt reflect.Type) bool {

	for _, fn := range receiver {

		if fn.Supports(rt) {

			return true
		}
	}

	return false
}

func (receiver Resolvers2) Name(param NameParam) string {

	for _, fn := range receiver {

		if fn.Supports(param.Reflection) {

			return fn.Name(param)
		}
	}

	return ""
}

func (receiver Resolvers2) ApplySchema(param ApplySchemaParam) {

	for _, fn := range receiver {

		if fn.Supports(param.Reflection) {

			fn.ApplySchema(param)
		}
	}

}

//func (receiver Resolvers2) Resolve(t reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	for _, fn := range receiver {
//
//		result, ok := fn(t, sp)
//		if ok {
//			return result, true
//		}
//	}
//
//	return nil, false
//}
