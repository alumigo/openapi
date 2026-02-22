package openapi

//
//import (
//	"strings"
//	"testing"
//
//	factory2 "github.com/aeralia/factory/factory"
//	"github.com/aeralia/http_reflection/decoder"
//	encoder3 "github.com/aeralia/http_reflection/encoder"
//	decoder3 "github.com/aeralia/http_server/decoder"
//	"github.com/aeralia/http_server/encoder"
//	"github.com/aeralia/http_server/handler"
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//	"github.com/aeralia/http_server/transaction"
//	request2 "github.com/aeralia/openapi/compiler/request"
//	"github.com/aeralia/openapi/compiler/resolver"
//	response2 "github.com/aeralia/openapi/compiler/response"
//	transaction2 "github.com/aeralia/openapi/compiler/transaction"
//	"github.com/aeralia/reflection/factory"
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	"github.com/stretchr/testify/assert"
//)
//
//type Request1 struct {
//	Name string `body:"name" apiDescription:"description" custom:"a,b"`
//}
//
//type Response1 struct {
//	Name string `body:"name"`
//}
//
//type ErrResponse2 struct {
//	Err2 string `body:"err2"`
//}
//
//type Error1 struct {
//}
//
//func (Error1) Error() string {
//	return "error 1"
//}
//
//type Error2 struct {
//}
//
//func (Error2) Error() string {
//	return "error 1"
//}
//
//func TestAnyConstruct(t *testing.T) {
//	t.Parallel()
//
//	ErrorHandler1 := transaction.NewErrorAny[struct{}, map[string]any, error](
//
//		transaction.NewError[struct{}, map[string]any, error](
//			//0,
//			request.NewRequest[struct{}]("", "", factory2.NewStatic(struct{}{}), []decoder3.DecoderT[struct{}]{}),
//			response.NewStdParam[map[string]any](
//				400,
//				factory2.NewMap[string, any](),
//				encoder.EncodersT[map[string]any]{
//					encoder3.JsonDefault[map[string]any](),
//				},
//				//nil,
//			),
//			func(h *handler.ParamError[struct{}, map[string]any, error]) (*handler.ParamError[struct{}, map[string]any, error], error) {
//
//				_, ok := h.Error.(*Error1)
//				if ok {
//					return h, nil
//				}
//				return h, h.Error
//			},
//			//gen.HandleT,
//		),
//	)
//
//	//
//	//ErrorHandler2 := transaction2.NewErrorAny(
//	//
//	//	transaction_error.NewStdErrorExchange[error, map[string]any](
//	//		1,
//	//		request.NewStdErrorParam([]decoder.DecoderT[error]{}),
//	//		response.NewStdParam[map[string]any](
//	//			422,
//	//			factory.NewCallback[map[string]any](func() map[string]any {
//	//				return make(map[string]any, 8)
//	//			}),
//	//			encoder.EncodersT[map[string]any]{
//	//				encoder.NewWrapOutput[map[string]any](encoder.NewJson[io.Output[map[string]any], map[string]any]()),
//	//			},
//	//			nil,
//	//		),
//	//		val.HandleT,
//	//	),
//	//)
//
//	ErrorHandler2 := transaction.NewErrorAny[struct{}, *ErrResponse2, error](
//
//		transaction.NewError[struct{}, *ErrResponse2, error](
//			//1,
//			request.NewRequest[struct{}]("", "", factory2.NewStatic(struct{}{}), []decoder3.DecoderT[struct{}]{}),
//			//request.NewStdErrorParam([]decoder.DecoderT[error]{}),
//			response.NewStdParam[*ErrResponse2](
//				422,
//				factory.NewGenericX[*ErrResponse2](),
//				encoder.EncodersT[*ErrResponse2]{
//					encoder3.JsonDefault[*ErrResponse2](),
//				},
//				//nil,
//			),
//			func(h *handler.ParamError[struct{}, *ErrResponse2, error]) (*handler.ParamError[struct{}, *ErrResponse2, error], error) {
//
//				_, ok := h.Error.(*Error2)
//				if ok {
//					return h, nil
//				}
//				return h, h.Error
//			},
//			//val.HandleT,
//		),
//	)
//
//	testCases := []struct {
//		name         string
//		error        error
//		transactions []transaction.TransactionT[any, any]
//		result       string
//	}{
//		{
//			name: "request 1",
//			transactions: []transaction.TransactionT[any, any]{
//				transaction.NewTransactionAny(
//					request2.NewOpenapi(
//						[]string{"tag1", "tag2"},
//						"request summary",
//						"request description",
//						request.NewRequest(
//							"GET",
//							"/path",
//							factory.NewGenericX[*Request1](),
//							decoder.StdHttpReflection[*Request1](),
//						),
//					),
//					response2.NewOpenapi(
//						"response description",
//						response.NewStdParam[*Response1](
//							201,
//							factory.NewGenericX[*Response1](),
//							encoder.EncodersT[*Response1]{
//								encoder3.JsonDefault[*Response1](),
//							},
//							//nil,
//						),
//					),
//					nil,
//					//handler.Noop,
//				),
//			},
//			result: `
//openapi: 3.0.0
//info:
//    summary: Summary
//    title: Title
//    description: Description
//    termsOfService: TermsOfService
//paths:
//    /path:
//        get:
//            tags:
//                - tag1
//                - tag2
//            summary: request summary
//            description: request description
//            requestBody:
//                content:
//                    application/json:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//                    application/x-www-form-urlencoded:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//                    multipart/form-data:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//            responses:
//                "201":
//                    description: response description
//                    content:
//                        application/json:
//                            schema:
//                                $ref: '#/components/schemas/OpenapiResponse1'
//components:
//    schemas:
//        OpenapiRequest1:
//            type: object
//            properties:
//                name:
//                    type: string
//                    description: description
//        OpenapiResponse1:
//            type: object
//            properties:
//                name:
//                    type: string
//`,
//		},
//		{
//			name: "with error 1",
//			transactions: []transaction.TransactionT[any, any]{
//				transaction2.NewStdExpectedErrors(
//					transaction.NewTransactionAny(
//						request2.NewOpenapi(
//							[]string{"tag1", "tag2"},
//							"request summary",
//							"request description",
//							request.NewRequest(
//								"GET",
//								"/path",
//								factory.NewGenericX[*Request1](),
//								decoder.StdHttpReflection[*Request1](),
//							),
//						),
//						response2.NewOpenapi(
//							"response description",
//							response.NewStdParam[*Response1](
//								201,
//								factory.NewGenericX[*Response1](),
//								encoder.EncodersT[*Response1]{
//									encoder3.JsonDefault[*Response1](),
//								},
//								//nil,
//							),
//						),
//						nil,
//						//handler.Noop,
//					),
//					[]error{&Error1{}, &Error2{}},
//				),
//			},
//			result: `
//openapi: 3.0.0
//info:
//    summary: Summary
//    title: Title
//    description: Description
//    termsOfService: TermsOfService
//paths:
//    /path:
//        get:
//            tags:
//                - tag1
//                - tag2
//            summary: request summary
//            description: request description
//            requestBody:
//                content:
//                    application/json:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//                    application/x-www-form-urlencoded:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//                    multipart/form-data:
//                        schema:
//                            $ref: '#/components/schemas/OpenapiRequest1'
//            responses:
//                "201":
//                    description: response description
//                    content:
//                        application/json:
//                            schema:
//                                $ref: '#/components/schemas/OpenapiResponse1'
//                "400":
//                    description: ""
//                    content:
//                        application/json:
//                            schema:
//                                $ref: '#/components/schemas/mapOf.string.object'
//                "422":
//                    description: ""
//                    content:
//                        application/json:
//                            schema:
//                                $ref: '#/components/schemas/OpenapiErrResponse2'
//components:
//    schemas:
//        OpenapiRequest1:
//            type: object
//            properties:
//                name:
//                    type: string
//                    description: description
//        OpenapiResponse1:
//            type: object
//            properties:
//                name:
//                    type: string
//        mapOf.string.object:
//            type: object
//            additionalProperties:
//                type: object
//        OpenapiErrResponse2:
//            type: object
//            properties:
//                err2:
//                    type: string
//`,
//		},
//	}
//
//	for _, testCase := range testCases {
//
//		t.Run(testCase.name, func(t *testing.T) {
//			t.Parallel()
//
//			{
//				trans := NewTransaction(
//					&base.Info{
//						Summary:        "Summary",
//						Title:          "Title",
//						Description:    "Description",
//						TermsOfService: "TermsOfService",
//					},
//					resolver.Default2("byte"),
//					[]transaction.ErrorT[any, any, error]{ErrorHandler2, ErrorHandler1},
//					[]string{"github.com/aeralia/openapi/compiler"},
//					schema.Parameter{
//						Description: "apiDescription",
//					},
//				)
//
//				for _, fn := range testCase.transactions {
//					trans.AddTransaction(fn)
//				}
//
//				render, err := trans.Document.Render()
//				assert.NoError(t, err)
//				assert.Equal(t, strings.TrimSpace(testCase.result), strings.TrimSpace(string(render)))
//
//			}
//
//		})
//	}
//}
