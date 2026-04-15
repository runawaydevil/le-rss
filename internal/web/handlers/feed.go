package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"lerss/internal/domain"
)

type FeedHandler struct {
	tmpl      *template.Template
	entryRepo domain.EntryRepository
	feedRepo  domain.FeedRepository
}

func NewFeedHandler(t *template.Template, er domain.EntryRepository, fr domain.FeedRepository) *FeedHandler {
	return &FeedHandler{
		tmpl:      t,
		entryRepo: er,
		feedRepo:  fr,
	}
}

// feedViewData campos usados por layouts/base, sidebar e content_feed.
type feedViewData struct {
	Layout    string
	Title     string
	ActiveNav string
	Entries   []*domain.Entry
}

type readerViewData struct {
	Layout    string
	Title     string
	ActiveNav string
	Entry     *domain.Entry
	Feed      *domain.Feed
	Body      template.HTML
}

func (h *FeedHandler) All(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	h.renderFeed(w, r, "Tudo", "all", func(ctx context.Context) ([]*domain.Entry, error) {
		return h.entryRepo.GetTopEntries(ctx, 100, 0)
	})
}

func (h *FeedHandler) Unread(w http.ResponseWriter, r *http.Request) {
	h.renderFeed(w, r, "Não lidos", "unread", func(ctx context.Context) ([]*domain.Entry, error) {
		return h.entryRepo.GetUnreadEntries(ctx, 100, 0)
	})
}

func (h *FeedHandler) Starred(w http.ResponseWriter, r *http.Request) {
	h.renderFeed(w, r, "Com estrela", "starred", func(ctx context.Context) ([]*domain.Entry, error) {
		return h.entryRepo.GetStarredEntries(ctx, 100, 0)
	})
}

func (h *FeedHandler) renderFeed(w http.ResponseWriter, r *http.Request, title, activeNav string, fetch func(context.Context) ([]*domain.Entry, error)) {
	entries, err := fetch(r.Context())
	if err != nil {
		log.Printf("feed list: %v", err)
		http.Error(w, "Falha ao carregar entradas", http.StatusInternalServerError)
		return
	}

	data := feedViewData{
		Layout:    "feed",
		Title:     title,
		ActiveNav: activeNav,
		Entries:   entries,
	}

	if err := h.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Printf("template: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ShowEntry página de leitura interna (modo leitor).
func (h *FeedHandler) ShowEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	entry, err := h.entryRepo.GetByID(ctx, id)
	if err != nil || entry == nil {
		http.Error(w, "não encontrado", http.StatusNotFound)
		return
	}

	var feed *domain.Feed
	if h.feedRepo != nil {
		feed, _ = h.feedRepo.GetByID(ctx, entry.FeedID)
	}

	if err := h.entryRepo.SetRead(ctx, id, true); err != nil {
		log.Printf("SetRead reader: %v", err)
	}
	entry.IsRead = true

	var body template.HTML
	if entry.ContentHTML != nil && *entry.ContentHTML != "" {
		body = template.HTML(*entry.ContentHTML)
	} else if entry.ContentText != nil && *entry.ContentText != "" {
		body = template.HTML("<div class=\"reader-plain\">" + template.HTMLEscapeString(*entry.ContentText) + "</div>")
	} else if entry.Summary != nil {
		body = template.HTML("<p class=\"reader-fallback\">" + template.HTMLEscapeString(*entry.Summary) + "</p>")
	} else {
		body = template.HTML("<p class=\"muted\">Sem conteúdo completo no feed. Use «Abrir no site».</p>")
	}

	data := readerViewData{
		Layout:    "reader",
		Title:     entry.Title,
		ActiveNav: "all",
		Entry:     entry,
		Feed:      feed,
		Body:      body,
	}

	if err := h.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Printf("reader template: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ToggleRead alterna lido e devolve o HTML do item (HTMX).
func (h *FeedHandler) ToggleRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	entry, err := h.entryRepo.GetByID(r.Context(), id)
	if err != nil || entry == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	newRead := !entry.IsRead
	if err := h.entryRepo.SetRead(r.Context(), id, newRead); err != nil {
		log.Printf("SetRead: %v", err)
		http.Error(w, "failed", http.StatusInternalServerError)
		return
	}
	entry.IsRead = newRead

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.ExecuteTemplate(w, "feed_item", entry); err != nil {
		log.Printf("feed_item template: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
