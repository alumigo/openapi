package openapi

import (
	"github.com/aeralia/http_server/transaction"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Transaction2 struct {
	*v3.Document
}

func NewTransaction2(info *base.Info) *Transaction2 {

	return &Transaction2{
		Document: &v3.Document{
			Version: "3.0.0",
			Info:    info,
			Paths: &v3.Paths{
				PathItems: orderedmap.New[string, *v3.PathItem](),
			},
			Components: &v3.Components{
				Schemas: orderedmap.New[string, *base.SchemaProxy](),
			},
		},
	}
}

func (this *Transaction2) AddTransaction2(transaction transaction.TransactionT[any, any]) {

}
