package multirender

import (
	"fmt"
	"html/template"
	"io"

	"github.com/gin-contrib/multitemplate"
)

func Register(registrar map[string]func(io.Writer)) map[string]func(io.Writer) {
	registrar["multirender"] = Init
	return registrar
}

func Init(writer io.Writer) {
	renderer := multitemplate.NewRenderer()

	template := template.New("test")
	renderer.Add("blah", template)

	fmt.Fprintf(writer, "%d\n", renderer.Instance("blah", "blah"))
}
