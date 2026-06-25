package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"

	"prospective-memory-controller/internal/scenarios"
)

type pageData struct {
	ScenarioNames []string
	SelectedName  string
	Error         string
	Result        any
}

func NewServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/scenario", handleScenario)
	mux.HandleFunc("/static/styles.css", handleStyles)
	return mux
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, pageData{ScenarioNames: scenarios.Names()})
}

func handleScenario(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	result, err := scenarios.Run(context.Background(), name)
	data := pageData{
		ScenarioNames: scenarios.Names(),
		SelectedName:  name,
		Result:        result,
	}
	if err != nil {
		data.Error = err.Error()
		data.Result = nil
	}
	render(w, data)
}

func render(w http.ResponseWriter, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTemplate.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

var pageTemplate = template.Must(template.New("page").Funcs(template.FuncMap{
	"statusClass": statusClass,
}).Parse(pageHTML))

func statusClass(value any) string {
	return template.HTMLEscapeString(toString(value))
}

func toString(value any) string {
	return fmt.Sprint(value)
}
