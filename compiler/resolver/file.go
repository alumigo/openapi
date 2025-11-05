package resolver

import (
	"mime/multipart"
	"reflect"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var fileTypes = map[reflect.Type]struct{}{
	reflect.TypeOf(multipart.FileHeader{}):        {},
	reflect.TypeOf(&multipart.FileHeader{}):       {},
	reflect.TypeOf((*multipart.File)(nil)).Elem(): {},
}

// FileBinary https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
func FileBinary() Resolver {
	return File("binary")
}

// FileByte https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
func FileByte() Resolver {
	return File("byte")
}

func File(format string) Resolver {

	return func(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {

		_, ok := fileTypes[p]
		if !ok {
			return nil, false
		}

		schema := sp.Schema()
		if schema == nil {

			return nil, false
		}

		schema.Type = []string{"string"}
		schema.Format = format

		return sp, true
	}

}
