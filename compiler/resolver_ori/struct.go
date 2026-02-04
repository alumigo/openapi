package resolver_ori

import (
	"reflect"
	"strings"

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

	name := param.Reflection.PkgPath() + "/" + param.Reflection.Name()
	for _, value := range param.Root {
		name = strings.TrimPrefix(name, value)
	}

	rawNames := strings.Split(name, "/")
	rawNames = lo.Filter(rawNames, func(item string, index int) bool {
		return len(item) > 0
	})
	rawNames = lo.Map(rawNames, func(item string, index int) string {
		return strings.ToUpper(string(item[0])) + item[1:]
	})
	return strings.Join(rawNames, "")

	//return "object"
}

func (this *Struct2) ApplySchema(param ApplySchemaParam) {

	schema := param.Schema.Schema()
	if schema == nil {
		return
	}

	schema.Type = []string{"object"}
}
