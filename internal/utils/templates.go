package utils

import (
	"html/template"
	"net/http"
)

func TemplateExecuter(w http.ResponseWriter, r *http.Response, temp string, data any) {
	tmp, err := template.ParseFiles("base.html", temp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmp.ExecuteTemplate(w, "base.html", data)
}