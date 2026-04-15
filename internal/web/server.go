package web

import (
	"html/template"
	"net/http"
	"lerss/internal/discovery"
	"lerss/internal/web/handlers"
)

type Server struct {
	cfg Config
}

func NewServer(cfg Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Start(addr string) error {
	tmpl := template.Must(template.ParseGlob("ui/templates/layouts/*.html"))
	template.Must(tmpl.ParseGlob("ui/templates/pages/*.html"))
	template.Must(tmpl.ParseGlob("ui/templates/partials/*.html"))

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("ui/static"))))
	mux.Handle("GET /static/img/", http.StripPrefix("/static/img/", http.FileServer(http.Dir("img"))))

	mediaRoot := s.cfg.MediaRoot
	if mediaRoot == "" {
		mediaRoot = "data"
	}
	mux.Handle("GET /media/", http.StripPrefix("/media/", http.FileServer(http.Dir(mediaRoot))))

	feedHandler := handlers.NewFeedHandler(tmpl, s.cfg.EntryRepo, s.cfg.FeedRepo)
	discoverSvc := discovery.NewService()
	discoverHandler := handlers.NewDiscoverHandler(tmpl, discoverSvc)
	importHandler := handlers.NewImportHandler(tmpl)
	mgmtHandler := handlers.NewMgmtHandler(tmpl, s.cfg.SourceRepo, s.cfg.FeedRepo, s.cfg.Ingester)

	mux.HandleFunc("GET /", feedHandler.All)
	mux.HandleFunc("GET /unread", feedHandler.Unread)
	mux.HandleFunc("GET /starred", feedHandler.Starred)
	mux.HandleFunc("GET /entries/{id}", feedHandler.ShowEntry)
	mux.HandleFunc("POST /entries/{id}/read", feedHandler.ToggleRead)

	mux.HandleFunc("GET /discover", discoverHandler.Show)
	mux.HandleFunc("POST /discover", discoverHandler.Process)

	mux.HandleFunc("GET /import", importHandler.Show)
	mux.HandleFunc("POST /import", importHandler.Process)

	mux.HandleFunc("GET /sources", mgmtHandler.Sources)
	mux.HandleFunc("POST /sources", mgmtHandler.Subscribe)
	mux.HandleFunc("POST /sources/bulk", mgmtHandler.SubscribeBulk)
	mux.HandleFunc("GET /jobs", mgmtHandler.Jobs)
	mux.HandleFunc("GET /settings", mgmtHandler.Settings)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok", "service":"lerss"}`))
	})

	return http.ListenAndServe(addr, mux)
}
