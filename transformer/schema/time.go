package schema

import (
	"reflect"
	"slices"
	"time"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var timeReflect = reflect.TypeOf(time.Time{})

//func Time(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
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

func (this *Time) Supports(rt NameParam) bool {

	return rt.Schema.Type() == timeReflect
}

//func (this *Time) Name(param NameParam) (string, bool) {
//
//	if !this.Supports(param) {
//
//		return "", false
//	}
//
//	return param.Schema.Type().Kind().String(), true
//}

func (this *Time) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	if !this.Supports(param) {

		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "string"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
		schema.Format = "date-time"
	}

	return result, true
}
