package handlers

import (
	"html/template"
	"net/http"

	"lerss/internal/discovery"
)

type DiscoverHandler struct {
	tmpl    *template.Template
	service *discovery.Service
}

func NewDiscoverHandler(t *template.Template, d *discovery.Service) *DiscoverHandler {
	return &DiscoverHandler{
		tmpl:    t,
		service: d,
	}
}

func (h *DiscoverHandler) Show(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Layout    string
		Title     string
		ActiveNav string
	}{
		Layout:    "discover",
		Title:     "Descobrir feeds",
		ActiveNav: "discover",
	}

	if err := h.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *DiscoverHandler) Process(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	targetURL := r.FormValue("url")
	if targetURL == "" {
		w.Write([]byte(`<div class="form-error">URL em falta</div>`))
		return
	}

	candidates, err := h.service.FindFeeds(r.Context(), targetURL)
	if err != nil {
		w.Write([]byte(`<div class="form-error">Erro: ` + template.HTMLEscapeString(err.Error()) + `</div>`))
		return
	}

	if len(candidates) == 0 {
		w.Write([]byte(`<div class="muted">Nenhum feed encontrado para ` + template.HTMLEscapeString(targetURL) + `</div>`))
		return
	}

	err = h.tmpl.ExecuteTemplate(w, "feed_candidates", candidates)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
