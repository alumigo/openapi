package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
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

		if fn.Supports(param.Schema.Reflection) {

			return fn.Name(param)
		}
	}

	return ""
}

//func (receiver Resolvers2) ApplySchema(param ApplySchemaParam) {
//
//	for _, fn := range receiver {
//
//		if fn.Supports(param.NameParam.Schema.Reflection) {
//
//			fn.ApplySchema(param)
//		}
//	}
//
//}

func (receiver Resolvers2) Schema(param NameParam) *base.SchemaProxy {

	for _, fn := range receiver {

		if fn.Supports(param.Schema.Reflection) {

			return fn.Schema(param)
		}
	}

	return nil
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
