package schema

import (
	"mime/multipart"
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
)

var fileTypes = map[reflect.Type]struct{}{
	reflect.TypeOf(multipart.FileHeader{}):        {},
	reflect.TypeOf(&multipart.FileHeader{}):       {},
	reflect.TypeOf((*multipart.File)(nil)).Elem(): {},
}

//
//// FileBinary https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
//func FileBinary() Resolver3 {
//	return File("binary")
//}
//
//// FileByte https://swagger.io/docs/specification/v3_0/data-models/data-types/#files
//func FileByte() Resolver3 {
//	return File("byte")
//}
//
//func File(format string) Resolver3 {
//
//	return func(p reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//		_, ok := fileTypes[p]
//		if !ok {
//			return nil, false
//		}
//
//		schema := sp.Bindable()
//		if schema == nil {
//
//			return nil, false
//		}
//
//		schema.Type = []string{"string"}
//		schema.Format = format
//
//		return sp, true
//	}
//
//}

type File struct {
	Format string
}

func NewFile(format string) *File {

	return &File{
		Format: format,
	}
}

func NewFileBinary() *File {

	return NewFile("binary")
}

func NewFileByte() *File {

	return NewFile("byte")
}

func (this *File) Supports(rt NameParam) (ok bool) {

	_, ok = fileTypes[rt.Schema.Type()]

	return
}

func (this *File) Name(param NameParam) (string, bool) {

	_, ok := fileTypes[param.Schema.Type()]
	return "file", ok
}

//func (this *File) ApplySchema(rt ApplySchemaParam) {
//
//	schema := rt.Struct.Struct()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"string"}
//	schema.Format = this.Format
//}

func (this *File) Schema(param NameParam) (*base.SchemaProxy, bool) {

	_, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result := base.CreateSchemaProxy(&base.Schema{})
	schema := result.Schema()

	Type := "string"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}
	schema.Format = this.Format
	return result, true
}
