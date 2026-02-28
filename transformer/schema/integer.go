package schema

import (
	"math"
	"reflect"
	"slices"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/samber/lo"
)

var integerFormats = map[reflect.Kind]IntegerFormat{
	reflect.Int:    {Format: "", Minimum: lo.ToPtr[float64](-math.MaxInt), Maximum: lo.ToPtr[float64](math.MaxInt)},
	reflect.Int8:   {Format: "", Minimum: lo.ToPtr[float64](-math.MaxInt8), Maximum: lo.ToPtr[float64](math.MaxInt8)},
	reflect.Int16:  {Format: "", Minimum: lo.ToPtr[float64](-math.MaxInt16), Maximum: lo.ToPtr[float64](math.MaxInt16)},
	reflect.Int32:  {Format: "int32"},
	reflect.Int64:  {Format: "int64"},
	reflect.Uint:   {Format: "", Minimum: lo.ToPtr[float64](0), Maximum: lo.ToPtr[float64](math.MaxUint)},
	reflect.Uint8:  {Format: "", Minimum: lo.ToPtr[float64](0), Maximum: lo.ToPtr[float64](math.MaxUint8)},
	reflect.Uint16: {Format: "", Minimum: lo.ToPtr[float64](0), Maximum: lo.ToPtr[float64](math.MaxUint16)},
	reflect.Uint32: {Format: "", Minimum: lo.ToPtr[float64](0), Maximum: lo.ToPtr[float64](math.MaxUint32)},
	reflect.Uint64: {Format: "", Minimum: lo.ToPtr[float64](0), Maximum: lo.ToPtr[float64](math.MaxUint64)},
}

type IntegerFormat struct {
	Format  string
	Minimum *float64
	Maximum *float64
}

//func Integer(r reflect.Type, sp *base.SchemaProxyRef) (*base.SchemaProxyRef, bool) {
//
//	format, ok := integerFormat[r.ComposeTypeKind()]
//	if !ok {
//		return nil, false
//	}
//
//	schema := sp.Bindable()
//	if schema == nil {
//
//		return nil, false
//	}
//
//	schema.Type = []string{"integer"}
//	schema.Format = format
//
//	return sp, true
//
//}

type Integer struct {
	//ComposeNonNilSchema
}

func NewInteger() *Integer {

	return &Integer{}
}

func (this *Integer) Supports(rt NameParam) bool {

	_, ok := integerFormats[rt.Schema.Type().Kind()]
	return ok
}

//func (this *Integer) Name(param NameParam) (string, bool) {
//
//	name, ok := integerFormats[param.Schema.Type().Kind()]
//	return name, ok
//}

//func (this *Integer) ApplySchema(param ApplySchemaParam) {
//
//	schema := param.Struct.Struct()
//	if schema == nil {
//		return
//	}
//
//	schema.Type = []string{"integer"}
//	schema.Format = integerFormat[param.NameParam.Struct.Type().ComposeTypeKind()]
//}

func (this *Integer) Schema(param NameParam, result *base.SchemaProxy) (*base.SchemaProxy, bool) {

	format, ok := integerFormats[param.Schema.Type().Kind()]
	if !ok {
		return result, false
	}

	result = UtilNotNilSchema(result)
	schema := result.Schema()

	Type := "integer"
	if !slices.Contains(schema.Type, Type) {
		schema.Type = append(schema.Type, Type)
	}

	schema.Format = format.Format
	schema.Minimum = format.Minimum
	schema.Maximum = format.Maximum

	return result, true
}
