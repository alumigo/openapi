package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var numberFormat = map[reflect.Kind]string{
	reflect.Float32: "number",
	reflect.Float64: "double",
}

func Float(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	format, ok := numberFormat[p.Kind()]
	if !ok {
		return nil, false
	}

	schema := sp.Schema()
	if schema == nil {

		return nil, false
	}

	schema.Type = []string{"number"}
	schema.Format = format

	return sp, true

}
