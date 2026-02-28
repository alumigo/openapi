package schema

import (
	"reflect"
)

//
//func ComposeTypeKind(
//	p reflect.Type,
//	sp *base.SchemaProxyRef,
//	Type string,
//	kinds ...reflect.ComposeTypeKind,
//) (*base.SchemaProxyRef, bool) {
//
//	return KindFn(p, sp, kinds, func(schema *base.Bindable) {
//
//		schema.Type = []string{Type}
//		//schema.Example = &yaml.Node{
//		//	Value: "1",
//		//}
//	})
//
//}
//
//func KindFn(
//	p reflect.Type,
//	sp *base.SchemaProxyRef,
//	kinds []reflect.ComposeTypeKind,
//	schemaFn func(*base.Bindable),
//) (*base.SchemaProxyRef, bool) {
//
//	if !lo.Contains(kinds, p.ComposeTypeKind()) {
//		return nil, false
//	}
//
//	schema := sp.Bindable()
//	if schema == nil {
//
//		return nil, false
//	}
//
//	schemaFn(schema)
//
//	return sp, true
//
//}

type ComposeTypeKind struct {
	kind reflect.Kind
}

//func NewComposeKind(kind reflect.Kind) ComposeTypeKind {
//
//	return ComposeTypeKind{
//		kind: kind,
//	}
//}

func (b ComposeTypeKind) Supports(rt NameParam) bool {

	return rt.Schema.Type().Kind() == b.kind

	//if rt.Schema.Type().Kind() == b.kind {
	//
	//	return b.schema, true
	//}
	//return nil, false
}
