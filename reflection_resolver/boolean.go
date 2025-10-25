package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

func Boolean(p reflect.Type) *base.Schema {

	if p.Kind() != reflect.Bool {
		return nil
	}

	return &base.Schema{
		Type: []string{"boolean"},
	}

}
