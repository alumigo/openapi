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

func (this *Time2) Supports(rt NameParam) (ok bool) {

	return rt.Schema.Type() == timeReflect
}

func (this *Time2) Name(param NameParam) string {

	return param.Schema.Type().Kind().String()
}

func (this *Time2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"number"}
	schema.Format = floatFormat[param.NameParam.Schema.Type().Kind()]
}

func (this *Time2) Schema(param NameParam) *base.SchemaProxy {

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"string"}
	schema.Format = "date-time"

	return result
}
