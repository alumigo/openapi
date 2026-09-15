module github.com/alumigo/openapi

go 1.27

replace (
	github.com/alumigo/chi => ../chi
	github.com/alumigo/container => ../container
	github.com/alumigo/content_type => ../content_type
	github.com/alumigo/conversion => ../conversion
	github.com/alumigo/errors => ../errors
	github.com/alumigo/factory => ../factory
	github.com/alumigo/function => ../function
	github.com/alumigo/http_binder => ../http_binder
	github.com/alumigo/http_reflection => ../http_reflection
	github.com/alumigo/http_server => ../http_server
	github.com/alumigo/i18n => ../i18n
	github.com/alumigo/number => ../number
	github.com/alumigo/reflection => ../reflection
	github.com/alumigo/schema => ../schema
	github.com/alumigo/sonic => ../sonic
	github.com/alumigo/types => ../types
	github.com/alumigo/validator => ../validator
	github.com/alumigo/value => ../value
	github.com/alumigo/wrapper => ../wrapper
)

require (
	github.com/IBM/fp-go v1.1.84
	github.com/alumigo/function v1.0.0
	github.com/alumigo/http_binder v1.0.0
	github.com/alumigo/http_server v1.0.0
	github.com/alumigo/schema v0.0.0-00010101000000-000000000000
	github.com/alumigo/wrapper v1.0.0
	github.com/elnormous/contenttype v1.0.4
	github.com/pb33f/libopenapi v0.23.0
	github.com/samber/lo v1.53.0
)

require (
	github.com/alumigo/container v0.0.0-00010101000000-000000000000 // indirect
	github.com/alumigo/content_type v1.0.0 // indirect
	github.com/alumigo/conversion v1.0.0 // indirect
	github.com/alumigo/errors v0.0.0-00010101000000-000000000000 // indirect
	github.com/alumigo/number v1.0.0 // indirect
	github.com/alumigo/types v0.0.0-00010101000000-000000000000 // indirect
	github.com/alumigo/validator v1.0.0 // indirect
	github.com/alumigo/value v1.0.0 // indirect
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.1 // indirect
	github.com/fatih/structtag v1.2.0 // indirect
	github.com/goccy/go-json v0.10.6 // indirect
	github.com/gookit/goutil v0.8.0 // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/speakeasy-api/jsonpath v0.6.2 // indirect
	github.com/wk8/go-ordered-map/v2 v2.1.9-0.20240815153524-6ea36470d1bd // indirect
	golang.org/x/text v0.42.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
