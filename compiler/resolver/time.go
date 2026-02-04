package resolver

import (
	"reflect"
	"time"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var timeReflect = reflect.TypeOf(time.Time{})

//func Time(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	if p != timeReflect {
//		return nil, false
//	}
//
//	schema := sp.Bindable()
//	if schema == nil {
//
//		return nil, false
//	}
//
//	schema.Type = []string{"string"}
//	schema.Format = "date-time"
//
//	return sp, true
//
//}

type Time2 struct {
}

func NewTime2() *Time2 {

	return &Time2{}
}

func (this *Time2) Supports(rt reflect.Type) (ok bool) {

	return rt == timeReflect
}

func (this *Time2) Name(param NameParam) string {

	return param.Schema.Reflection.Kind().String()
}

func (this *Time2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"number"}
	schema.Format = floatFormat[param.NameParam.Schema.Reflection.Kind()]
}

func (this *Time2) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"string"}
	schema.Format = "date-time"

	return result
}
