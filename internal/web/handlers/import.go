package handlers

import (
	"html/template"
	"net/http"

	"lerss/internal/importing"
)

type ImportHandler struct {
	tmpl *template.Template
}

func NewImportHandler(t *template.Template) *ImportHandler {
	return &ImportHandler{tmpl: t}
}

func (h *ImportHandler) Show(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Layout    string
		Title     string
		ActiveNav string
	}{
		Layout:    "import",
		Title:     "Importar OPML",
		ActiveNav: "import",
	}
	if err := h.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *ImportHandler) Process(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("opml_file")
	if err != nil {
		w.Write([]byte(`<div class="form-error">Erro ao ler o ficheiro.</div>`))
		return
	}
	defer file.Close()

	candidates, err := importing.ParseOPML(r.Context(), file)
	if err != nil {
		w.Write([]byte(`<div class="form-error">Parse: ` + template.HTMLEscapeString(err.Error()) + `</div>`))
		return
	}

	err = h.tmpl.ExecuteTemplate(w, "feed_candidates", candidates)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
