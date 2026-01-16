package openapi

//
//import (
//	"fmt"
//	"slices"
//	"strconv"
//	"strings"
//
//	"github.com/aeralia/http_server/component"
//	"github.com/aeralia/http_server/decoders"
//	request2 "github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//	"github.com/aeralia/http_server/transaction"
//	decoder2 "github.com/aeralia/openapi/decoder"
//	openapi_encoder "github.com/aeralia/openapi/encoder"
//	openapi_reflection_resolver "github.com/aeralia/openapi/reflection_resolver"
//	openapi_request "github.com/aeralia/openapi/request"
//	response2 "github.com/aeralia/openapi/response"
//	openapi_schema "github.com/aeralia/openapi/schema"
//	"github.com/aeralia/wrapper/wrapper"
//	"github.com/elnormous/contenttype"
//	"github.com/pb33f/libopenapi/datamodel/high/base"
//	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
//	"github.com/pb33f/libopenapi/orderedmap"
//	"github.com/samber/lo"
//	"gopkg.in/yaml.v3"
//)
//
//type TransactionT struct {
//	*v3.Document
//}
//
//func NewTransaction(info *base.Info) *TransactionT {
//
//	return &TransactionT{
//		Document: &v3.Document{
//			Version: "3.0.0",
//			Info:    info,
//			Paths: &v3.Paths{
//				PathItems: orderedmap.New[string, *v3.PathItem](),
//			},
//			Components: &v3.Components{
//				Schemas: orderedmap.New[string, *base.SchemaProxy](),
//			},
//		},
//	}
//}
//
//func (this *TransactionT) AddTransaction(transaction transaction.TransactionT[any, any]) {
//
//	operation := this.request(transaction.RequestT())
//
//	this.response(transaction.ResponseT(), operation)
//}
//
//func (this *TransactionT) request(req request2.RequestT[any]) *v3.Operation {
//
//	path := req.Path()
//
//	item, ok := this.Document.Paths.PathItems.Get(path)
//	if !ok {
//		item = &v3.PathItem{}
//		this.Document.Paths.PathItems.Set(path, item)
//	}
//
//	operation := &v3.Operation{
//		RequestBody: &v3.RequestBody{
//			Content: orderedmap.New[string, *v3.MediaType](),
//		},
//		Responses: &v3.Responses{
//			Codes:      orderedmap.New[string, *v3.ResponseT](),
//			Extensions: orderedmap.New[string, *yaml.Node](),
//		},
//	}
//
//	switch req.Method() {
//	case "GET", "Get", "get":
//		item.Get = operation
//	case "PUT", "Put", "put":
//		item.Put = operation
//	case "POST", "Post", "post":
//		item.Post = operation
//	case "DELETE", "Delete", "delete":
//		item.Delete = operation
//	case "OPTIONS", "Options", "options":
//		item.Options = operation
//	case "HEAD", "Head", "head":
//		item.Head = operation
//	case "PATCH", "Patch", "patch":
//		item.Patch = operation
//	case "TRACE", "Trace", "trace":
//		item.Trace = operation
//	default:
//		item.Get = operation
//	}
//
//	if container, ok := wrapper.Unwraps[openapi_request.RequestT](req); ok {
//		operation.Summary = container.Summary()
//		operation.Description = container.Description()
//		operation.Tags = container.Tags()
//	}
//
//	contentTypes := map[string]contenttype.MediaType{}
//	{
//		for _, DecoderT := range req.DecodersT() {
//			for _, contentType := range DecoderT.ContentTypes() {
//				contentTypes[contentType.MIME()] = contentType
//			}
//		}
//	}
//
//	parameters := orderedmap.New[string, *v3.Parameter]()
//
//	for _, contentType := range contentTypes {
//
//		DecodersT := decoders.MatchRequestMediaTypeMediaType[any](req.DecodersT(), contentType)
//
//		for _, DecoderT := range DecodersT {
//
//			if container, ok := wrapper.Unwraps[decoder2.DecoderT](DecoderT); ok {
//
//				Type := DecoderT.Source()
//				switch Type {
//				case component.BodyT:
//					Bindable := this.decoders(container.Bindable())
//					operation.RequestBody.Content.Set(contentType.MIME(), &v3.MediaType{
//						Bindable: Bindable,
//					})
//				default:
//
//					for _, value := range this.sortedSchema(container.Bindable().Children) {
//						parameters.Set(value.GetKey, &v3.Parameter{
//							Name:   value.GetKey,
//							In:     Type.String(),
//							Bindable: this.decoders(value.Value),
//						})
//
//					}
//				}
//			}
//		}
//	}
//
//	for parameter := parameters.First(); parameter != nil; parameter = parameter.Next() {
//
//		operation.Parameters = append(operation.Parameters, parameter.Value())
//	}
//
//	return operation
//}
//
//func (this *TransactionT) ref(name string) string {
//
//	return fmt.Sprintf("#/components/schemas/%s", name)
//}
//
//func (this *TransactionT) componentName(name string) string {
//
//	return lo.PascalCase(name)
//}
//
//func (this *TransactionT) sortedSchema(maps map[string]openapi_schema.Bindable) []lo.Entry[string, openapi_schema.Bindable] {
//
//	schemas := lo.MapToSlice(maps, func(key string, value openapi_schema.Bindable) lo.Entry[string, openapi_schema.Bindable] {
//		return lo.Entry[string, openapi_schema.Bindable]{
//			GetKey:   key,
//			Value: value,
//		}
//	})
//	slices.SortFunc(schemas, func(a, b lo.Entry[string, openapi_schema.Bindable]) int {
//		return strings.Compare(a.GetKey, b.GetKey)
//	})
//
//	return schemas
//}
//
//func (this *TransactionT) decoders(definition openapi_schema.Bindable) *base.SchemaProxy {
//
//	resolvers := openapi_reflection_resolver.Default("byte")
//
//	properties := orderedmap.New[string, *base.SchemaProxy]()
//
//	Bindable := resolvers.Resolve(definition.Value)
//
//	if Bindable == nil {
//		return nil
//	}
//
//	if definition.item != nil {
//		SchemaItem := this.decoders(*definition.item)
//		Bindable.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
//			A: SchemaItem,
//		}
//	}
//
//	if len(definition.Children) > 0 {
//
//		for _, pair := range this.sortedSchema(definition.Children) {
//
//			childrenSchema := this.decoders(pair.Value)
//			if childrenSchema != nil {
//				properties.Set(pair.GetKey, childrenSchema)
//			}
//
//		}
//
//		name := lo.PascalCase(definition.Name)
//		Bindable.Properties = properties
//		this.Document.Components.Schemas.Set(name, base.CreateSchemaProxy(Bindable))
//		return base.CreateSchemaProxyRef(this.ref(name))
//	}
//
//	return base.CreateSchemaProxy(Bindable)
//
//}
//
//func (this *TransactionT) response(res response.ResponseT[any], operation *v3.Operation) {
//
//	Map := operation.Responses.Codes
//
//	status := strconv.Itoa(res.Status())
//
//	apiResponse, ok := Map.Get(status)
//	if !ok {
//		apiResponse = &v3.ResponseT{
//			Content: orderedmap.New[string, *v3.MediaType](),
//		}
//		Map.Set(status, apiResponse)
//	}
//
//	okResponseContentMap := orderedmap.New[string, *v3.Header]()
//	for _, enc := range res.EncodersT() {
//
//		if container, ok := wrapper.Unwraps[openapi_encoder.EncoderT](enc); ok {
//
//			for _, contentType := range enc.ContentTypes() {
//
//				if body := this.decoders(container.BodyT()); body != nil {
//
//					apiResponse.Content.Set(contentType.MIME(), &v3.MediaType{
//						Bindable: body,
//					})
//				}
//
//				for _, value := range this.sortedSchema(container.Header().Children) {
//
//					okResponseContentMap.Set(value.GetKey, &v3.Header{
//						Bindable: this.decoders(value.Value),
//					})
//
//				}
//			}
//
//		}
//	}
//
//	if container, ok := wrapper.Unwraps[response2.ResponseT](res); ok {
//		apiResponse.Description = container.Description()
//		apiResponse.Headers = okResponseContentMap
//	}
//
//}
