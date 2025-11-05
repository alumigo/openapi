package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

func Kind(
	p reflect.Type,
	sp *base.SchemaProxy,
	Type string,
	kinds ...reflect.Kind,
) (*base.SchemaProxy, bool) {

	return KindFn(p, sp, kinds, func(schema *base.Schema) {

		schema.Type = []string{Type}
	})

}

func KindFn(
	p reflect.Type,
	sp *base.SchemaProxy,
	kinds []reflect.Kind,
	schemaFn func(*base.Schema),
) (*base.SchemaProxy, bool) {

	if !lo.Contains(kinds, p.Kind()) {
		return nil, false
	}

	schema := sp.Schema()
	if schema == nil {

		return nil, false
	}

	schemaFn(schema)

	return sp, true

}
