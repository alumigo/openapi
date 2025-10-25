package info

type Std struct {
	title       string
	description string
	version     string
}

func NewStd(
	title string,
	description string,
	version string,
) *Std {
	return &Std{
		title:       title,
		description: description,
		version:     version,
	}
}

func (receiver *Std) Title() string {

	return receiver.title
}
func (receiver *Std) Description() string {

	return receiver.description
}
func (receiver *Std) Version() string {

	return receiver.version
}
