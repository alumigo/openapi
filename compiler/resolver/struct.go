package resolver

import (
	"reflect"
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

//func Struct(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
//
//	return Kind(p, sp, "object", reflect.Struct)
//
//}

type Struct2 struct {
	Kind
}

func NewStruct2() *Struct2 {

	return &Struct2{
		Kind: NewKind(reflect.Struct),
	}
}

func (this *Struct2) Name(param NameParam) string {

	name := param.Schema.Reflection.PkgPath() + "/" + param.Schema.Reflection.Name()
	for _, value := range param.Root {
		name = strings.TrimPrefix(name, value)
	}

	return lo.PascalCase(name)

}

func (this *Struct2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"object"}
}

func (this *Struct2) Schema(param NameParam) *base.SchemaProxy {

	s := NewSchema(Parameter{})
	return s.Schema(param)

	//result := base.CreateSchemaProxy(&base.Schema{})
	//
	//result.Schema().Type = []string{"object"}
	//return result
}
