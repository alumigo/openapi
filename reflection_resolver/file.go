package reflection_resolver

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"mime/multipart"
	"reflect"
)

var fileTypes = map[reflect.Type]struct{}{
	reflect.TypeOf(multipart.FileHeader{}):        {},
	reflect.TypeOf(&multipart.FileHeader{}):       {},
	reflect.TypeOf((*multipart.File)(nil)).Elem(): {},
}

// FileBinary https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
func FileBinary(format string) Resolver {
	return File("binary")
}

// FileByte https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
func FileByte() Resolver {
	return File("byte")
}

func File(format string) Resolver {

	return func(p reflect.Type) *base.Schema {

		_, ok := fileTypes[p]
		if !ok {
			return nil
		}
		schema := &base.Schema{
			Type:   []string{"string"},
			Format: format,
		}
		return schema
	}

}
