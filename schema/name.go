package schema

import (
	"strings"

	"github.com/alumigo/schema"
	"github.com/samber/lo"
)

func Name(Root []string, Suffix string, Schema schema.Schema) string {

	name := Schema.Type().PkgPath() + "/" + Schema.Type().Name()
	for _, value := range Root {
		name = strings.TrimPrefix(name, value)
	}

	return lo.PascalCase(name) + lo.PascalCase(Suffix)

}
