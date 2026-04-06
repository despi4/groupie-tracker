package errorHandle

import (
	"html/template"
	"net/http"
	"strconv"
)

const error = "errorPage"

func NewErrorHandle(tmpl *template.Template) *ErrorHandle {
	return &ErrorHandle{tmpl: tmpl}
}

func (e *ErrorHandle) ErrorRender(w http.ResponseWriter, err *HTTPError) {
	data := ErrorTmpl{
		Title:     "Error" + strconv.Itoa(err.Code),
		ErrorCode: err.Code,
		ErrorMsg:  err.Message,
	}

	w.WriteHeader(err.Code)
	e.tmpl.ExecuteTemplate(w, error, data)
}
