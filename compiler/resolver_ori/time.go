package resolver_ori

import (
	"reflect"
	"time"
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

	return param.Reflection.Kind().String()
}

func (this *Time2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"number"}
	schema.Format = floatFormat[param.Reflection.Kind()]
}
