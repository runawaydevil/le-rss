package web

import (
	"crypto/subtle"
	"html/template"
	"net/http"
	"os"
	"time"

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
	mgmtHandler := handlers.NewMgmtHandler(tmpl, s.cfg.SourceRepo, s.cfg.FeedRepo, s.cfg.Ingester)

	mux.HandleFunc("GET /", feedHandler.All)
	mux.HandleFunc("GET /entries/{id}", feedHandler.ShowEntry)
	mux.HandleFunc("POST /entries/{id}/read", feedHandler.ToggleRead)

	mux.HandleFunc("GET /discover", discoverHandler.Show)
	mux.HandleFunc("POST /discover", discoverHandler.Process)

	mux.HandleFunc("POST /sources", mgmtHandler.Subscribe)
	mux.HandleFunc("POST /sources/bulk", mgmtHandler.SubscribeBulk)

	adminUser := os.Getenv("ADMIN_USER")
	adminPass := os.Getenv("ADMIN_PASS")
	sessionSecret := "lerss-secret-cookie-value" // Hardcoded for simplicity in this version

	// Admin Middleware
	adminAuth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("admin_session")
			if err != nil || cookie.Value != sessionSecret {
				http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		}
	}

	mux.HandleFunc("GET /admin/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`
<!DOCTYPE html>
<html>
<head><title>Admin Login</title><style>body{font-family:sans-serif;display:flex;justify-content:center;align-items:center;height:100vh;background:#f5f5f5;} form{background:#fff;padding:2rem;border-radius:8px;box-shadow:0 2px 4px rgba(0,0,0,0.1);display:flex;flex-direction:column;gap:1rem;} input{padding:0.5rem;font-size:1rem;} button{padding:0.5rem;background:#0066cc;color:#fff;border:none;border-radius:4px;cursor:pointer;}</style></head>
<body>
<form method="POST" action="/admin/login">
	<h2>Admin Login</h2>
	<input type="text" name="username" placeholder="Username" required>
	<input type="password" name="password" placeholder="Password" required>
	<button type="submit">Login</button>
</form>
</body>
</html>`))
	})

	mux.HandleFunc("POST /admin/login", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		user := r.FormValue("username")
		pass := r.FormValue("password")

		if adminUser != "" && adminPass != "" {
			if subtle.ConstantTimeCompare([]byte(user), []byte(adminUser)) == 1 && subtle.ConstantTimeCompare([]byte(pass), []byte(adminPass)) == 1 {
				http.SetCookie(w, &http.Cookie{
					Name:     "admin_session",
					Value:    sessionSecret,
					Path:     "/",
					HttpOnly: true,
					Expires:  time.Now().Add(24 * time.Hour),
				})
				http.Redirect(w, r, "/admin", http.StatusSeeOther)
				return
			}
		}
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	})

	mux.HandleFunc("POST /admin/logout", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name:     "admin_session",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Expires:  time.Unix(0, 0),
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /admin", adminAuth(mgmtHandler.Sources))
	mux.HandleFunc("POST /admin/sources/{id}/approve", adminAuth(mgmtHandler.ApproveSource))
	mux.HandleFunc("POST /admin/sources/{id}/reject", adminAuth(mgmtHandler.RejectSource))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok", "service":"lerss"}`))
	})

	return http.ListenAndServe(addr, mux)
}
