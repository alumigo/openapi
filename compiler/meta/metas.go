package meta

import (
	"github.com/gookit/goutil/arrutil"
)

type Metas []Meta

func NewMetasFromAny(values []any) Metas {

	return arrutil.Map(values, func(input any) (target Meta, find bool) {
		target, find = input.(Meta)
		return target, find
	})
}

func (this Metas) Call(any any) {

	for _, meta := range this {
		meta(any)
	}
}
