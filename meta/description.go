package meta

//
//import (
//	"strings"
//
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//)
//
//func Description(description string) Meta {
//
//	return func(any any) {
//
//		switch v := any.(type) {
//		case *base.Schema:
//			v.Description = strings.TrimSpace(v.Description + " " + description)
//		case *v3.Parameter:
//			v.Description = strings.TrimSpace(v.Description + " " + description)
//		}
//
//	}
//}
