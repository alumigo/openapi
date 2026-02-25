package schema

import (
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

type Resolvers []Resolver

//func (receiver Resolvers) Supports(rt NameParam) bool {
//
//	for _, fn := range receiver {
//
//		if fn.Supports(rt) {
//
//			return true
//		}
//	}
//
//	return false
//}

func (receiver Resolvers) Name(param NameParam) (name string, ok bool) {

	for _, fn := range receiver {

		name, ok = fn.Name(param)
		if ok {
			return
		}
	}

	return "", false
}

//func (receiver Resolvers) ApplySchema(param ApplySchemaParam) {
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

func (receiver Resolvers) Schema(param NameParam) (name *base.SchemaProxy, ok bool) {

	for _, fn := range receiver {

		name, ok = fn.Schema(param)
		if ok {
			return
		}
	}

	return nil, false
}

//func (receiver Resolvers) Resolve(t reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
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
