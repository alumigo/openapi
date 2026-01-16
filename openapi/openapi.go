package openapi

//
//import (
//	"github.com/aeralia/http_server/transaction"
//	openapi_compiler "github.com/aeralia/openapi/compiler"
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//)
//
//func OpenApi(transactions []transaction.TransactionT[any, any]) *v3.Document {
//
//	pathItemMap := orderedmap.New[string, *v3.PathItem]()
//
//	components := &v3.Components{
//		Schemas: orderedmap.New[string, *base.SchemaProxy](),
//	}
//
//	for _, val := range transactions {
//		openapi_compiler.TransactionT(val, pathItemMap, components)
//	}
//
//	doc := &v3.Document{
//		Version: "3.0.0",
//		Info: &base.Info{
//			Title: "Useless API",
//			Contact: &base.Contact{
//				Name:  "quobix",
//				Email: "buckaroo@pb33f.io",
//			},
//			Version: "1.0.1",
//		},
//		Paths: &v3.Paths{
//			PathItems: pathItemMap,
//		},
//		Components: components,
//	}
//
//	return doc
//}
