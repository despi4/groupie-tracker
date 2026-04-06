package errorHandle

import "html/template"

type ErrorTmpl struct {
	Title     string
	ErrorCode int
	ErrorMsg  string
}

type HTTPError struct {
	Code    int
	Message string
}

type ErrorHandle struct {
	tmpl *template.Template
}
