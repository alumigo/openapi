package schema

//
//import (
//	"reflect"
//	"strings"
//
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	"github.com/samber/lo"
//)
//
////func Struct(p reflect.Type, sp *base.SchemaProxy) (*base.SchemaProxy, bool) {
////
////	return Kind(p, sp, "object", reflect.Struct)
////
////}
//
//type Struct struct {
//	Kind
//}
//
//func NewStruct() *Struct {
//
//	return &Struct{
//		Kind: NewKind(reflect.Struct),
//	}
//}
//
//func (this *Struct) Name(param NameParam) (string, bool) {
//
//	if !this.Supports(param) {
//		return "", false
//	}
//
//	name := param.Schema.Type().PkgPath() + "/" + param.Schema.Type().Name()
//	for _, value := range param.Root {
//		name = strings.TrimPrefix(name, value)
//	}
//
//	return lo.PascalCase(name), true
//
//}
//
////func (this *Struct) ApplySchema(param ApplySchemaParam) {
////
////	schema := param.Schema.Schema()
////	if schema == nil {
////		return
////	}
////
////	schema.Type = []string{"object"}
////}
//
//func (this *Struct) Schema(param NameParam) (*base.SchemaProxy, bool) {
//
//	if !this.Supports(param) {
//		return nil, false
//	}
//
//	s := NewSchema( /*Parameter{}*/ )
//	return s.Schema(param)
//
//	//result := base.CreateSchemaProxy(&base.Schema{})
//	//
//	//result.Schema().Type = []string{"object"}
//	//return result
//}
