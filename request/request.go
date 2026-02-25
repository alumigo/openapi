package request

type OpenapiRequest interface {
	Tags() []string
	Summary() string
	Description() string
}
