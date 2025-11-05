package request

type Request interface {
	Tags() []string
	Summary() string
	Description() string
}
