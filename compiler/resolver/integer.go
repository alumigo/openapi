package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var integerFormat = map[reflect.Kind]string{
	reflect.Int:    "int32",
	reflect.Int8:   "int8",
	reflect.Int16:  "int16",
	reflect.Int32:  "int32",
	reflect.Int64:  "int64",
	reflect.Uint:   "uint32",
	reflect.Uint8:  "uint8",
	reflect.Uint16: "uint16",
	reflect.Uint32: "uint32",
	reflect.Uint64: "uint64",
}

func Integer(r reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	format, ok := integerFormat[r.Kind()]
	if !ok {
		return nil, false
	}

	schema := sp.Schema()
	if schema == nil {

		return nil, false
	}

	schema.Type = []string{"integer"}
	schema.Format = format

	return sp, true

}
