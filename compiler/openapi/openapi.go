package openapi

import (
	"net/http"
	"net/http/httptest"

	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction_error"
	"github.com/aeralia/openapi/compiler/request"
	"github.com/aeralia/openapi/compiler/resolver"
	"github.com/aeralia/openapi/compiler/response"
	transaction2 "github.com/aeralia/openapi/compiler/transaction"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

type Openapi struct {
	*v3.Document
	resolver.Resolver
	ErrorHandler    []transaction_error.Error
	Roots           []string
	SchemaParameter resolver.Parameter
}

func NewTransaction(
	info *base.Info,
	res resolver.Resolver,
	errorHandler []transaction_error.Error,
	roots []string,
	schemaParameter resolver.Parameter,
) *Openapi {

	result := &Openapi{
		SchemaParameter: schemaParameter,
		ErrorHandler:    errorHandler,
		Roots:           roots,
		Resolver:        res,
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

	//result.Document.Components.Schemas.Set("Nothing.A", func() *base.SchemaProxy {
	//
	//	nothingSchema := base.CreateSchemaProxy(&base.Schema{
	//		Type: []string{"object"},
	//		Properties: func() *orderedmap.Map[string, *base.SchemaProxy] {
	//			propMap := orderedmap.New[string, *base.SchemaProxy]()
	//			propMap.Set("name", base.CreateSchemaProxy(&base.Schema{
	//				Type: []string{"string"},
	//				//Example: &yaml.Node{Value: "ghost"},
	//			}))
	//			propMap.Set("age", base.CreateSchemaProxy(&base.Schema{
	//				Type: []string{"integer"},
	//				//Example: &yaml.Node{Value: "1"},
	//			}))
	//			propMap.Set("mapOf", base.CreateSchemaProxy(&base.Schema{
	//				Type: []string{"object"},
	//				AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
	//					A: base.CreateSchemaProxy(&base.Schema{
	//						Type: []string{"string"},
	//						//Example: &yaml.Node{Value: "ghost"},
	//					}),
	//				},
	//				//Example: &yaml.Node{Value: "1"},
	//			}))
	//			propMap.Set("listof", base.CreateSchemaProxy(&base.Schema{
	//				Type: []string{"array"},
	//				Items: func() *base.DynamicValue[*base.SchemaProxy, bool] {
	//
	//					return &base.DynamicValue[*base.SchemaProxy, bool]{
	//						A: base.CreateSchemaProxy(&base.Schema{
	//							Type: []string{"string"},
	//							//Example: &yaml.Node{Value: "ghost"},
	//						}),
	//					}
	//
	//				}(),
	//				//Example: &yaml.Node{Value: "1"},
	//			}))
	//
	//			propMap.Set("sub", base.CreateSchemaProxy(&base.Schema{
	//				Type: []string{"object"},
	//				Properties: func() *orderedmap.Map[string, *base.SchemaProxy] {
	//
	//					subpropMap := orderedmap.New[string, *base.SchemaProxy]()
	//					subpropMap.Set("name", base.CreateSchemaProxy(&base.Schema{
	//						Type: []string{"string"},
	//						//Example: &yaml.Node{Value: "ghost"},
	//					}))
	//					subpropMap.Set("age", base.CreateSchemaProxy(&base.Schema{
	//						Type: []string{"integer"},
	//						//Example: &yaml.Node{Value: "1"},
	//					}))
	//
	//					return subpropMap
	//				}(),
	//				//Example: &yaml.Node{Value: "1"},
	//			}))
	//
	//			return propMap
	//		}(),
	//	})
	//
	//	return nothingSchema
	//}())

	return result
}

func (this *Openapi) Openapi() *v3.Document {

	return this.Document
}

func (this *Openapi) AddTransaction(trx transaction.Transaction) error {

	//return nil

	req := request.NewCompiler(trx.Request(), this.Roots, this.SchemaParameter)

	operation := req.ToOpenApi(this.Document, this.Resolver)
	res := response.NewStd[any](trx.Response(), this.Roots, this.SchemaParameter)
	res.ToOpenApi(this.Document, operation, this.Resolver)

	withError, ok := trx.(transaction2.ExpectedErrors)
	if ok {
		rs := httptest.NewRecorder()

		rq, err := http.NewRequest(http.MethodGet, "/", nil)
		if err != nil {
			return err
		}

		for _, expectedErr := range withError.Errors() {

			for _, handler := range this.ErrorHandler {
				resultErr := handler.Handle(rq, rs, expectedErr)
				if resultErr == nil {
					eRes := response.NewStd[any](handler.Response(), this.Roots, this.SchemaParameter)
					eRes.ToOpenApi(this.Document, operation, this.Resolver)
				}
			}
		}
	}

	return nil
}
