package template

import (
	"bytes"
	_ "embed"
	"html/template"
)

type Remote struct {
	Title    string
	Path     string
	PathApi  string
	Template RemoteTemplate
}

func (this *Remote) Render() (*bytes.Buffer, error) {

	parsed, err := template.New("openApi").Parse(string(this.Template))
	if err != nil {
		return nil, err
	}

	buffer := &bytes.Buffer{}
	err = parsed.Execute(buffer, this)
	if err != nil {
		return nil, err
	}

	return buffer, nil
}
