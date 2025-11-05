package openapi

import (
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/openapi/compiler/request"
	"github.com/aeralia/openapi/compiler/resolver"
	"github.com/aeralia/openapi/compiler/response"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Openapi struct {
	*v3.Document
	resolver.Resolver
}

func NewTransaction(info *base.Info, res resolver.Resolver) *Openapi {

	return &Openapi{
		Resolver: res,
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

func (this *Openapi) Openapi() *v3.Document {

	return this.Document
}

func (this *Openapi) AddTransaction(transaction transaction.Transaction[any, any]) {

	req := request.NewCompiler(transaction.Request())
	operation := req.ToOpenApi(this.Document, this.Resolver)

	res := response.NewStd(transaction.Response())
	res.ToOpenApi(this.Document, operation, this.Resolver)
}
