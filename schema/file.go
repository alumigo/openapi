package schema

import (
	"mime/multipart"
	"reflect"
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

var fileTypes = map[reflect.Type]struct{}{
	reflect.TypeOf(multipart.FileHeader{}):        {},
	reflect.TypeOf(&multipart.FileHeader{}):       {},
	reflect.TypeOf((*multipart.File)(nil)).Elem(): {},
}

type File struct {
	Format string
}

func NewFile() *File {

	return &File{}
}

func (this *File) Supports(rt NameParam) (ok bool) {

	_, ok = fileTypes[rt.Schema.Type()]

	return
}

func (this *File) Name(param NameParam) (string, bool) {

	_, ok := fileTypes[param.Schema.Type()]
	return "file", ok
}

func (this *File) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	_, ok := this.Name(param)
	if !ok {
		return nil, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	switch strings.ToLower(param.Mime) {
	case "application/octet-stream":
		schema.Type = lo.Uniq(append(schema.Type, "string"))
		schema.Format = "binary"

	case "multipart/form-data":
		schema.Type = lo.Uniq(append(schema.Type, "string"))
		schema.Format = "byte"

	case "application/json":
		schema.Type = lo.Uniq(append(schema.Type, "string"))
		schema.Format = "byte"

	}

	schema.Format = this.Format
	return result, true
}
