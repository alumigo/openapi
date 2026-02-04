package resolver_ori

import (
	"reflect"
)

var floatFormat = map[reflect.Kind]string{
	reflect.Float32: "number",
	reflect.Float64: "double",
}

//func Float(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	format, ok := floatFormat[p.Kind()]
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
//	schema.Type = []string{"number"}
//	schema.Format = format
//
//	return sp, true
//
//}

type Float struct {
}

func NewFloat() *Float {

	return &Float{}
}

func (this *Float) Supports(rt reflect.Type) (ok bool) {

	_, ok = floatFormat[rt.Kind()]
	return
}

func (this *Float) Name(param NameParam) string {

	return param.Reflection.Kind().String()
}

func (this *Float) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"number"}
	schema.Format = floatFormat[param.Reflection.Kind()]
}
