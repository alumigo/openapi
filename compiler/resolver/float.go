package resolver

import (
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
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

//func (this *Float) Supports(rt NameParam) (ok bool) {
//
//	_, ok = floatFormat[rt.Schema.Type().Kind()]
//	return
//}

func (this *Float) Name(param NameParam) (string, bool) {

	name, ok := floatFormat[param.Schema.Type().Kind()]
	return name, ok
}

//func (this *Float) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"number"}
//	schema.Format = floatFormat[param.NameParam.Schema.Type().Kind()]
//}

func (this *Float) Schema(param NameParam) (*base.SchemaProxy, bool) {

	name, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"number"}
	schema.Format = name

	return result, true
}
