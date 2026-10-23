package template

import _ "embed"

type RemoteTemplate string

//go:embed stoplight.tpl
var Stoplight RemoteTemplate

//go:embed redoc.tpl
var Redoc RemoteTemplate
