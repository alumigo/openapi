package openapi

import (
	"strings"
	"testing"

	"github.com/aeralia/http_reflection/decoder"
	encoder3 "github.com/aeralia/http_reflection/encoder"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	request2 "github.com/aeralia/openapi/compiler/request"
	"github.com/aeralia/openapi/compiler/resolver"
	response2 "github.com/aeralia/openapi/compiler/response"
	"github.com/aeralia/reflection/factory"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/stretchr/testify/assert"
)

type Request1 struct {
	Name string `body:"name"`
}

type Response1 struct {
	Name string `body:"name"`
}

func TestAnyConstruct(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		error        error
		transactions []transaction.Transaction[any, any]
		result       string
	}{
		{
			name: "request 1",
			transactions: []transaction.Transaction[any, any]{
				transaction.NewTransactionAny(
					request2.NewOpenapi(
						[]string{"tag1", "tag2"},
						"request summary",
						"request description",
						request.NewRequest(
							"GET",
							"/path",
							factory.NewGenericX[*Request1](),
							decoder.StdHttpReflection[*Request1](),
						),
					),
					response2.NewOpenapi(
						"response description",
						response.NewStdParam[*Response1](
							201,
							factory.NewGenericX[*Response1](),
							encoder.Encoders[*Response1]{
								encoder3.JsonDefault[*Response1](),
							},
							nil,
						),
					),
					handler.Passthru,
				),
			},
			result: `
openapi: 3.0.0
info:
    summary: Summary
    title: Title
    description: Description
    termsOfService: TermsOfService
paths:
    /path:
        get:
            tags:
                - tag1
                - tag2
            summary: request summary
            description: request description
            requestBody:
                content:
                    application/json:
                        schema:
                            $ref: '#/components/schemas/github.com/aeralia/openapi/compiler/openapi.Request1'
                    application/x-www-form-urlencoded:
                        schema:
                            $ref: '#/components/schemas/github.com/aeralia/openapi/compiler/openapi.Request1'
                    multipart/form-data:
                        schema:
                            $ref: '#/components/schemas/github.com/aeralia/openapi/compiler/openapi.Request1'
            responses:
                "201":
                    description: "response description"
                    content:
                        application/json:
                            schema:
                                $ref: '#/components/schemas/github.com/aeralia/openapi/compiler/openapi.Response1'
components:
    schemas:
        github.com/aeralia/openapi/compiler/openapi.Request1:
            type: object
            properties:
                name:
                    type: string
        github.com/aeralia/openapi/compiler/openapi.Response1:
            type: object
            properties:
                name:
                    type: string
`,
		},
	}

	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			{
				trans := NewTransaction(
					&base.Info{
						Summary:        "Summary",
						Title:          "Title",
						Description:    "Description",
						TermsOfService: "TermsOfService",
					},
					resolver.Default("byte").Resolve,
				)

				for _, fn := range testCase.transactions {
					trans.AddTransaction(fn)
				}

				render, err := trans.Document.Render()
				assert.NoError(t, err)
				assert.Equal(t, strings.TrimSpace(testCase.result), strings.TrimSpace(string(render)))

			}

		})
	}
}
