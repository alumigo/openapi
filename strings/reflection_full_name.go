package strings

import (
	"github.com/samber/lo"
	"reflect"
)

func ReflectionFullName(ref reflect.Type) string {

	return lo.PascalCase(ref.PkgPath() + "/" + ref.Name())
}
