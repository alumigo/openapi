package resolver

import (
	"reflect"
)

//
//func Kind(
//	p reflect.Type,
//	sp *base.SchemaProxy,
//	Type string,
//	kinds ...reflect.Kind,
//) (*base.SchemaProxy, bool) {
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
//	sp *base.SchemaProxy,
//	kinds []reflect.Kind,
//	schemaFn func(*base.Bindable),
//) (*base.SchemaProxy, bool) {
//
//	if !lo.Contains(kinds, p.Kind()) {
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

type Kind struct {
	kind reflect.Kind
}

func NewKind(kind reflect.Kind) Kind {

	return Kind{
		kind: kind,
	}
}

func (b Kind) Supports(rt NameParam) bool {

	return rt.Schema.Type().Kind() == b.kind
}
