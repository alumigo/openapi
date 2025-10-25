package compiler

import (
	"fmt"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoders"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	decoder2 "github.com/aeralia/openapi/decoder"
	openapi_encoder "github.com/aeralia/openapi/encoder"
	openapi_reflection_resolver "github.com/aeralia/openapi/reflection_resolver"
	openapi_request "github.com/aeralia/openapi/request"
	response2 "github.com/aeralia/openapi/response"
	openapi_schema "github.com/aeralia/openapi/schema"
	"github.com/aeralia/wrapper/wrapper"
	"github.com/elnormous/contenttype"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"

	"strconv"
)

func Transaction(
	transaction transaction.Exchange[any, any],
	pathItemMap *orderedmap.Map[string, *v3.PathItem],
	components *v3.Components,
) {

	operation := Request(transaction, pathItemMap, components)
	responseMap := operation.Responses.Codes
	Response(transaction.Response(), responseMap, components)
}

func Request(transaction transaction.Exchange[any, any], pathItemMap *orderedmap.Map[string, *v3.PathItem], components *v3.Components) *v3.Operation {

	req := transaction.Request()

	path := req.Path()

	item, ok := pathItemMap.Get(path)
	if !ok {
		item = &v3.PathItem{}
		pathItemMap.Set(path, item)
	}

	operation := &v3.Operation{
		RequestBody: &v3.RequestBody{
			Content: orderedmap.New[string, *v3.MediaType](),
		},
		Responses: &v3.Responses{
			Codes:      orderedmap.New[string, *v3.Response](),
			Extensions: orderedmap.New[string, *yaml.Node](),
		},
	}

	// creat

	//var operationRef **v3.Operation
	switch req.Method() {
	case "GET", "Get", "get":
		item.Get = operation
	case "PUT", "Put", "put":
		item.Put = operation
	case "POST", "Post", "post":
		item.Post = operation
	case "DELETE", "Delete", "delete":
		item.Delete = operation
	case "OPTIONS", "Options", "options":
		item.Options = operation
	case "HEAD", "Head", "head":
		item.Head = operation
	case "PATCH", "Patch", "patch":
		item.Patch = operation
	case "TRACE", "Trace", "trace":
		item.Trace = operation
	default:
		item.Get = operation
	}

	if container, ok := wrapper.Unwraps[openapi_request.Request](req); ok {
		operation.Summary = container.Summary()
		operation.Description = container.Description()
		operation.Tags = container.Tags()
	}

	contentTypes := orderedmap.New[string, contenttype.MediaType]()
	{
		for _, Decoder := range req.Decoders() {
			for _, contentType := range Decoder.ContentTypes() {
				contentTypes.Set(contentType.MIME(), contentType)
			}
		}
	}

	contentTypes2 := map[string]contenttype.MediaType{}
	{
		for _, Decoder := range req.Decoders() {
			for _, contentType := range Decoder.ContentTypes() {
				contentTypes2[contentType.MIME()] = contentType
			}
		}
	}

	_ = contentTypes2
	parameters := orderedmap.New[string, *v3.Parameter]()

	for _, contentType := range contentTypes2 {

		decoders := decoders.MatchRequestMediaTypeMediaType[any](req.Decoders(), contentType)

		for _, Decoder := range decoders {

			if container, ok := wrapper.Unwraps[decoder2.Decoder](Decoder); ok {

				t := Decoder.Source()
				if t == component.Body {
					Schema := Decoders(container.Schema(), components)
					operation.RequestBody.Content.Set(contentType.MIME(), &v3.MediaType{
						Schema: Schema,
					})
				} else {
					for name, definition := range container.Schema().Children {

						parameters.Set(name, &v3.Parameter{
							Name:   name,
							In:     t.String(),
							Schema: Decoders(definition, components),
						})

					}
				}

			}
		}
	}

	for parameter := parameters.First(); parameter != nil; parameter = parameter.Next() {

		operation.Parameters = append(operation.Parameters, parameter.Value())
	}

	return operation
}

func Ref(name string) string {
	return fmt.Sprintf("#/components/schemas/%s", name)
}

func Decoders(definition openapi_schema.Schema, components *v3.Components) *base.SchemaProxy {

	resolvers := openapi_reflection_resolver.Default("byte")

	properties := orderedmap.New[string, *base.SchemaProxy]()

	schema := resolvers.Resolve(definition.Value)

	if definition.Item != nil {
		SchemaItem := Decoders(*definition.Item, components)
		schema.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
			A: SchemaItem,
		}
	}

	for key, children := range definition.Children {

		childrenSchema := Decoders(children, components)
		if childrenSchema != nil {

			properties.Set(key, childrenSchema)
		}

	}

	if len(definition.Children) > 0 {
		name := lo.PascalCase(definition.Name)
		schema.Properties = properties
		components.Schemas.Set(name, base.CreateSchemaProxy(schema))
		return base.CreateSchemaProxyRef(Ref(name))
	} else {
		return base.CreateSchemaProxy(schema)

	}

}

func Response(res response.Response[any], Map *orderedmap.Map[string, *v3.Response], components *v3.Components) {

	status := strconv.Itoa(res.Status())

	apiResponse, ok := Map.Get(status)
	if !ok {
		apiResponse = &v3.Response{
			Content: orderedmap.New[string, *v3.MediaType](),
		}
		Map.Set(status, apiResponse)
	}

	okResponseContentMap := orderedmap.New[string, *v3.Header]()
	for _, enc := range res.Encoders() {

		if container, ok := wrapper.Unwraps[openapi_encoder.Encoder](enc); ok {

			for _, contentType := range enc.ContentTypes() {

				if body := Decoders(container.Body(), components); body != nil {
					apiResponse.Content.Set(contentType.MIME(), &v3.MediaType{
						Schema: body,
					})
				}

				for name, definition := range container.Header().Children {

					okResponseContentMap.Set(name, &v3.Header{
						Schema: Decoders(definition, components),
					})

				}
			}

		}
	}

	if container, ok := wrapper.Unwraps[response2.Response](res); ok {
		apiResponse.Description = container.Description()
		apiResponse.Headers = okResponseContentMap
	}

}
