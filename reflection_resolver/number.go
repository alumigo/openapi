package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

var numberFormat = map[reflect.Kind]string{
	reflect.Float32: "number",
	reflect.Float64: "double",
}

func Number(p reflect.Type) *base.Schema {

	format, ok := numberFormat[p.Kind()]
	if !ok {
		return nil
	}

	schema := &base.Schema{
		Type:   []string{"number"},
		Format: format,
	}
	return schema

}
