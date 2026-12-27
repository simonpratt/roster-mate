// Package mail builds, renders and sends the roster email (docs/ux-spec.md §6.8) and the roster
// changes email (§6.9). Each HTML part is a Go html/template rendered from an apps/email React
// Email component and committed; each plain-text part is a hand-written text/template.
package mail

import (
	"embed"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
)

//go:embed templates/*.tmpl
var templates embed.FS

var (
	htmlTmpl = htmltemplate.Must(htmltemplate.ParseFS(templates, "templates/roster.html.tmpl"))
	textTmpl = texttemplate.Must(texttemplate.ParseFS(templates, "templates/roster.txt.tmpl"))

	changesHTMLTmpl = htmltemplate.Must(htmltemplate.ParseFS(templates, "templates/changes.html.tmpl"))
	changesTextTmpl = texttemplate.Must(texttemplate.ParseFS(templates, "templates/changes.txt.tmpl"))
)

// RosterEmail is the view the templates fill. Every value is precomputed, colours included,
// because the HTML template's actions hold no literals (React escapes quotes when it renders).
type RosterEmail struct {
	Subject   string // "New roster: 26 Oct – 22 Nov"
	Preheader string // hidden preview text
	Range     string // the heading, "Mon 26 Oct – Sun 22 Nov 2026"
	Summary   string // "17 working shifts over four weeks."
	Weeks     []Week
}

// Week is one Monday-to-Sunday block of rows.
type Week struct {
	Title string // "Week of Mon 26 Oct"
	Rows  []Row
}

// Row is one date. The style fields are CSS colours, a font weight and a border, each a whole CSS
// property value in the HTML template.
type Row struct {
	Date  string // "Mon 26 Oct"
	Code  string // the shift code, or "–" for an unrostered date
	Label string // "Night", an Other code's letters, or "Not rostered"

	ChipBg, ChipFg, ChipLine string
	LabelFg, LabelWeight     string
	DateFg, RowBg, RowLine   string
}

// Render fills the roster email's HTML and plain-text templates with e.
func Render(e RosterEmail) (html, text string, err error) {
	return render(htmlTmpl, textTmpl, e)
}

// RenderChanges fills the roster changes email's HTML and plain-text templates with e.
func RenderChanges(e ChangesEmail) (html, text string, err error) {
	return render(changesHTMLTmpl, changesTextTmpl, e)
}

func render(html *htmltemplate.Template, text *texttemplate.Template, e any) (string, string, error) {
	var h, t strings.Builder
	if err := html.Execute(&h, e); err != nil {
		return "", "", err
	}
	if err := text.Execute(&t, e); err != nil {
		return "", "", err
	}
	return h.String(), t.String(), nil
}
