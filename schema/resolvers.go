package schema

import (
	"github.com/pb33f/libopenapi/datamodel/high/base"
)

type Resolvers []Schema

func SchemasAll(param NameParam, schemas []Schema, proxy *base.SchemaProxy) (*base.SchemaProxy, bool) {

	var oks bool
	for i, fn := range schemas {
		_ = i
		//fmt.Println(i)
		result, ok := fn.Schema(param, proxy)
		if ok {
			oks = true
			proxy = result
		}
	}

	return proxy, oks
}
