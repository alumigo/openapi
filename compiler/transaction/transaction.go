package transaction

type ExpectedErrors /*[StdRequest any, Res any]*/ interface {
	Errors() []error
}
