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

//func Integer(r reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	format, ok := integerFormat[r.Kind()]
//	if !ok {
//		return nil, false
//	}
//
//	schema := sp.Bindable()
//	if schema == nil {
//
//		return nil, false
//	}
//
//	schema.Type = []string{"integer"}
//	schema.Format = format
//
//	return sp, true
//
//}

type Integer struct {
}

func NewInteger() *Integer {

	return &Integer{}
}

//func (this *Integer) Supports(rt NameParam) (ok bool) {
//
//	_, ok = integerFormat[rt.Schema.Type().Kind()]
//	return
//}

func (this *Integer) Name(param NameParam) (string, bool) {

	name, ok := integerFormat[param.Schema.Type().Kind()]
	return name, ok
}

//func (this *Integer) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"integer"}
//	schema.Format = integerFormat[param.NameParam.Schema.Type().Kind()]
//}

func (this *Integer) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"integer"}
	schema.Format = name

	return result, true
}
