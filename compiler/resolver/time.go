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

type Time struct {
}

func NewTime() *Time {

	return &Time{}
}

func (this *Time) Supports(rt NameParam) (ok bool) {

	return rt.Schema.Type() == timeReflect
}

func (this *Time) Name(param NameParam) (string, bool) {

	if !this.Supports(param) {

		return "", false
	}

	return param.Schema.Type().Kind().String(), true
}

//func (this *Time) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Schema.Schema()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"number"}
//	schema.Format = floatFormat[param.NameParam.Schema.Type().Kind()]
//}

func (this *Time) Schema(param NameParam) (*base.SchemaProxy, bool) {

	if !this.Supports(param) {

		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	schema.Type = []string{"string"}
	schema.Format = "date-time"

	return result, true
}
