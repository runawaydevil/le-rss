package handlers

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/oklog/ulid/v2"

	"lerss/internal/domain"
	"lerss/internal/favicon"
)

// PollScheduler corre um poll imediato após subscrever.
type PollScheduler interface {
	Execute(ctx context.Context, feedID string) error
}

type MgmtHandler struct {
	tmpl       *template.Template
	sourceRepo domain.SourceRepository
	feedRepo   domain.FeedRepository
	scheduler  PollScheduler
}

func NewMgmtHandler(t *template.Template, sr domain.SourceRepository, fr domain.FeedRepository, sched PollScheduler) *MgmtHandler {
	return &MgmtHandler{
		tmpl:       t,
		sourceRepo: sr,
		feedRepo:   fr,
		scheduler:  sched,
	}
}

type sourcesPageData struct {
	Layout    string
	Title     string
	ActiveNav string
	Feeds     []*domain.Feed
}

func (h *MgmtHandler) Sources(w http.ResponseWriter, r *http.Request) {
	feeds, err := h.feedRepo.List(r.Context())
	if err != nil {
		log.Printf("list feeds: %v", err)
		http.Error(w, "Falha ao listar feeds", http.StatusInternalServerError)
		return
	}

	data := sourcesPageData{
		Layout:    "sources",
		Title:     "Fontes",
		ActiveNav: "sources",
		Feeds:     feeds,
	}
	if err := h.tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *MgmtHandler) Jobs(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Layout    string
		Title     string
		ActiveNav string
	}{
		Layout:    "jobs",
		Title:     "Jobs",
		ActiveNav: "jobs",
	}
	h.tmpl.ExecuteTemplate(w, "base.html", data)
}

func (h *MgmtHandler) Settings(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Layout    string
		Title     string
		ActiveNav string
	}{
		Layout:    "settings",
		Title:     "Definições",
		ActiveNav: "settings",
	}
	h.tmpl.ExecuteTemplate(w, "base.html", data)
}

// subscribeFeed cria fonte+feed se o URL ainda não existir.
// skipped=true quando já existe feed com o mesmo feed_url.
func (h *MgmtHandler) subscribeFeed(ctx context.Context, feedURL string) (feedID string, skipped bool, err error) {
	existing, err := h.feedRepo.GetByFeedURL(ctx, feedURL)
	if err != nil {
		return "", false, err
	}
	if existing != nil {
		return "", true, nil
	}

	fp := gofeed.NewParser()
	parsed, err := fp.ParseURL(feedURL)
	if err != nil {
		return "", false, err
	}

	display := feedURL
	canonical := feedURL
	if parsed != nil {
		if parsed.Title != "" {
			display = parsed.Title
		}
		if parsed.Link != "" {
			canonical = parsed.Link
		}
	}

	now := time.Now().UTC()
	sourceID := ulid.Make().String()
	src := &domain.Source{
		ID:           sourceID,
		Type:         "rss",
		CanonicalURL: canonical,
		DisplayName:  display,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := h.sourceRepo.Create(ctx, src); err != nil {
		return "", false, fmt.Errorf("criar fonte: %w", err)
	}

	pollMin := 60
	if v := os.Getenv("POLL_INTERVAL_DEFAULT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			pollMin = n
		}
	}

	feedID = ulid.Make().String()
	title := display
	var titlePtr *string
	if parsed != nil && parsed.Title != "" {
		t := parsed.Title
		titlePtr = &t
	} else {
		titlePtr = &title
	}

	site := canonical
	fd := &domain.Feed{
		ID:                     feedID,
		SourceID:               sourceID,
		FeedURL:                feedURL,
		SiteURL:                &site,
		Format:                 "rss",
		Title:                  titlePtr,
		PollingIntervalMinutes: pollMin,
		NextPollAt:             now,
		HealthStatus:           "healthy",
		IsActive:               true,
		CreatedAt:              now,
		UpdatedAt:              now,
	}
	if err := h.feedRepo.Create(ctx, fd); err != nil {
		return "", false, fmt.Errorf("criar feed: %w", err)
	}

	if canonical != "" {
		ictx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		if icon := favicon.ResolveFromPage(ictx, canonical); icon != "" {
			if fresh, err := h.feedRepo.GetByID(ictx, feedID); err == nil && fresh != nil {
				fresh.FaviconURL = &icon
				_ = h.feedRepo.Update(ictx, fresh)
			}
		}
	}

	if h.scheduler != nil {
		go func(id string) {
			c, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			if err := h.scheduler.Execute(c, id); err != nil {
				log.Printf("initial poll %s: %v", id, err)
			}
		}(feedID)
	}

	return feedID, false, nil
}

// Subscribe processa POST /sources (subscrição a partir do discover ou OPML).
func (h *MgmtHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	feedURL := r.FormValue("feed_url")
	if feedURL == "" {
		http.Error(w, "feed_url obrigatório", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	_, skipped, err := h.subscribeFeed(ctx, feedURL)
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<div class="form-error">Não foi possível obter o feed: ` + template.HTMLEscapeString(err.Error()) + `</div>`))
		return
	}

	if skipped {
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(`<div class="form-ok">Este feed já estava subscrito. <a href="/sources">Fontes</a></div>`))
			return
		}
		http.Redirect(w, r, "/sources", http.StatusSeeOther)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<div class="form-ok">Subscrito. <a href="/">Ver entradas</a> · <a href="/sources">Fontes</a></div>`))
		return
	}
	http.Redirect(w, r, "/sources", http.StatusSeeOther)
}

// SubscribeBulk processa POST /sources/bulk (vários feed_url no formulário).
func (h *MgmtHandler) SubscribeBulk(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	raw := r.Form["feed_url"]
	var urls []string
	for _, u := range raw {
		u = strings.TrimSpace(u)
		if u != "" {
			urls = append(urls, u)
		}
	}
	if len(urls) == 0 {
		http.Error(w, "nenhum feed_url", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	var nOK, nSkip, nFail int
	var failLines []string
	for _, u := range urls {
		_, skipped, err := h.subscribeFeed(ctx, u)
		if skipped {
			nSkip++
			continue
		}
		if err != nil {
			nFail++
			failLines = append(failLines, template.HTMLEscapeString(u)+": "+template.HTMLEscapeString(err.Error()))
			continue
		}
		nOK++
	}

	var b strings.Builder
	b.WriteString(`<div class="bulk-summary">`)
	b.WriteString(`<p class="form-ok">`)
	fmt.Fprintf(&b, "Concluído: <strong>%d</strong> novos, <strong>%d</strong> já existentes", nOK, nSkip)
	if nFail > 0 {
		fmt.Fprintf(&b, ", <strong>%d</strong> falhas", nFail)
	}
	b.WriteString(`.</p>`)
	if len(failLines) > 0 {
		b.WriteString(`<ul class="bulk-errors">`)
		for _, line := range failLines {
			b.WriteString(`<li>`)
			b.WriteString(line)
			b.WriteString(`</li>`)
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`<p><a href="/sources">Ver fontes</a> · <a href="/">Entradas</a></p>`)
	b.WriteString(`</div>`)

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(b.String()))
		return
	}
	http.Redirect(w, r, "/sources", http.StatusSeeOther)
}
