package utils

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
)

func FindModuleRoot() (string, error) {
	if root := os.Getenv("APP_ROOT"); root != "" {
		return root, nil
	}

	// fallback: walk up looking for go.mod (works during local development)
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("module root not found")
		}
		dir = parent
	}
}

func TemplateExecuter(w http.ResponseWriter, r *http.Request, temp string, data any) error {
	root, err := FindModuleRoot()
	if err != nil {
		return fmt.Errorf("Error getting root, %v\n", err)
	}
	base := filepath.Join(root, "web", "templates", "base.html")
	file := filepath.Join(root, "web", "templates", temp+".html")
	funcMap := template.FuncMap{
		"mul": func(a, b int) int { return a * b },
	}
	tmp := template.New("").Funcs(funcMap)
	tmp, err = tmp.ParseFiles(base, file)
	if err != nil {
		ErrorViewer(w, r, http.StatusInternalServerError, "Template error "+file)
		return err
	}

	return tmp.ExecuteTemplate(w, "base", data)
}

func ErrorViewer(w http.ResponseWriter, r *http.Request, code int, msg string) {
	root, err := FindModuleRoot()
	if err != nil {
		fmt.Printf("Error getting root, %v\n", err)
		return
	}
	error_page := filepath.Join(root, "web", "templates", "error.html")
	tmp, err := template.ParseFiles(error_page)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	type Data struct {
		Code int
		Msg  string
	}
	data := Data{
		Code: code,
		Msg:  msg,
	}
	if err := tmp.ExecuteTemplate(w, "error.html", data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
