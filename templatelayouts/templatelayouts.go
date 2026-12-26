package templatelayouts

import (
	"database/sql"
	"html/template"
	"io"
)

type Saying struct {
	ID uint
	Original    string
	Translation string
	Meaning     string
	WhenToUse   sql.NullString
	Example     sql.NullString
	LanguageId  uint
	Language    Language
}

type Language struct {
	ID uint
	Name string
}

func Register(registrar map[string]func(io.Writer)) map[string]func(io.Writer) {
	registrar["templatelayouts"] = Init
	return registrar
}

type j = map[string]any

func Init(w io.Writer) {

	tmpl := template.Must(template.ParseFiles(
		"templatelayouts/index.gohtml",
		"templatelayouts/body.gohtml",
		"templatelayouts/sayingsList.gohtml",
	))

	lang := Language{
		Name: "English",
	}
	tmpl.Execute(w, j{
		"sayings": []Saying{{
			ID: 1,
			Original: "blah",
			Translation: "blah",
			Meaning: "blah",
			LanguageId: 1,
			Language: lang,
		}},
		"languages": lang,
	})
}
