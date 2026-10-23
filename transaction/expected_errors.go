package transaction

type ExpectedErrors interface {
	Errors() []error
}
