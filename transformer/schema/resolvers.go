package schema

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

//type Resolvers3 []Resolver3
//
//func (receiver Resolvers3) Resolve(t reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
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

type Resolvers []Schema

func SchemasAll(param NameParam, schemas []Schema, proxy *base.SchemaProxy) (*base.SchemaProxy, bool) {

	var oks bool
	for i, fn := range schemas {
		_ = i
		//fmt.Println(i)
		result, ok := fn.Schema(param, proxy)
		if ok {
			oks = true
			proxy = result
		}
	}

	return proxy, oks
}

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

//func (receiver Resolvers) Name(param NameParam) (name string, ok bool) {
//
//	for _, fn := range receiver {
//
//		name, ok = fn.Name(param)
//		if ok {
//			return
//		}
//	}
//
//	return "", false
//}

//func (receiver Resolvers) ApplySchema(param ApplySchemaParam) {
//
//	for _, fn := range receiver {
//
//		if fn.Supports(param.NameParam.Struct.Reflection) {
//
//			fn.ApplySchema(param)
//		}
//	}
//
//}

//func (receiver Resolvers) Schema(param NameParam, proxy *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	var oks bool
//	for _, fn := range receiver {
//
//		result, ok := fn.Schema(param, proxy)
//		if ok {
//			oks = true
//			proxy = result
//		}
//	}
//
//	return proxy, oks
//}

//func (receiver Resolvers) Resolve(t reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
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
