package handlers

import (
	"html/template"
	"log"
	"net/http"

	"lerss/internal/storage/sqlite"
)

func HandleIndex(db *sqlite.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// In a real app we'd fetch actual items here
		// items := db.GetLatestItems()
		
		tmpl, err := template.ParseFiles(
			"ui/templates/base.html",
			"ui/templates/index.html",
		)
		if err != nil {
			log.Printf("Template error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		data := struct {
			Title string
		}{
			Title: "Le RSS",
		}

		err = tmpl.ExecuteTemplate(w, "base", data)
		if err != nil {
			log.Printf("Template execute error: %v", err)
		}
	}
}
