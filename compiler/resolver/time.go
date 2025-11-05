package resolver

import (
	"reflect"
	"time"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var timeReflect = reflect.TypeOf(time.Time{})

func Time(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

	if p != timeReflect {
		return nil, false
	}

	schema := sp.Schema()
	if schema == nil {

		return nil, false
	}

	schema.Type = []string{"string"}
	schema.Format = "date-time"

	return sp, true

}
