package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
	"time"
)

var timeReflect = reflect.TypeOf(time.Time{})

func Time(p reflect.Type) *base.Schema {

	if p != timeReflect {
		return nil
	}

	schema := &base.Schema{
		Type:   []string{"string"},
		Format: "date-time",
	}
	return schema

}
