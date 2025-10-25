package openapi

type Std struct {
	description string
	tags        []string
	summary     string
}

func NewStd(
	summary string,
	tags []string,
	description string,
) *Std {
	return &Std{
		summary:     summary,
		tags:        tags,
		description: description,
	}
}

func (receiver *Std) Description() string {

	return receiver.description
}
func (receiver *Std) Tags() []string {

	return receiver.tags
}
func (receiver *Std) Summary() string {

	return receiver.summary
}
