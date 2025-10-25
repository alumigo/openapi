package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"reflect"
)

type Resolver func(p reflect.Type) *base.Schema
