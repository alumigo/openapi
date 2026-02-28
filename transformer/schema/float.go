package schema

import (
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var floatFormat = map[reflect.Kind]string{
	reflect.Float32: "float",
	reflect.Float64: "double",
}

//func Float(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	format, ok := floatFormat[p.ComposeTypeKind()]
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

// func (this *Float) Supports(rt NameParam) (ok bool) {
//
//		_, ok = floatFormat[rt.Struct.Type().ComposeTypeKind()]
//		return
//	}
func (this *Float) Supports(rt NameParam) bool {

	_, ok := floatFormat[rt.Schema.Type().Kind()]
	return ok
}

func (this *Float) Name(param NameParam) (string, bool) {

	name, ok := floatFormat[param.Schema.Type().Kind()]
	return name, ok
}

//func (this *Float) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Struct.Struct()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"number"}
//	schema.Format = floatFormat[param.NameParam.Struct.Type().ComposeTypeKind()]
//}

func (this *Float) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	format, ok := floatFormat[param.Schema.Type().Kind()]
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "number"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}
	schema.Format = format

	return result, true
}
