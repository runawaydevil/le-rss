package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"lerss/internal/adapters"
	"lerss/internal/pipeline"
	"lerss/internal/scheduler"
	"lerss/internal/storage/sqlite"
	"lerss/internal/web"
)

func main() {
	log.Println("Booting Le RSS core...")

	dbPath := os.Getenv("SQLITE_PATH")
	if dbPath == "" {
		dbPath = "lerss.db"
	}

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	db, err := sqlite.NewDB(dbPath)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}

	if err := db.RunMigrations("migrations/001_core_schema.sql"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	if err := db.MigrateV2(); err != nil {
		log.Fatalf("failed to migrate v2: %v", err)
	}

	mediaRoot := os.Getenv("MEDIA_ROOT")
	if mediaRoot == "" {
		mediaRoot = "data"
	}
	if err := os.MkdirAll(filepath.Join(mediaRoot, "thumbnails"), 0o755); err != nil {
		log.Fatalf("media dir: %v", err)
	}

	feedRepo := sqlite.NewFeedRepo(db)
	entryRepo := sqlite.NewEntryRepo(db)
	sourceRepo := sqlite.NewSourceRepo(db)

	registry := adapters.NewRegistry()
	registry.Register(adapters.NewRSSAdapter())

	ingester := pipeline.NewIngester(feedRepo, entryRepo, registry, mediaRoot)

	sched := scheduler.NewScheduler(feedRepo, ingester)
	log.Println("Starting background scheduler...")
	go sched.Start(context.Background())

	log.Printf("Starting UI Web Server on :%s...", appPort)
	srv := web.NewServer(web.Config{
		EntryRepo:  entryRepo,
		SourceRepo: sourceRepo,
		FeedRepo:   feedRepo,
		Ingester:   ingester,
		MediaRoot:  mediaRoot,
	})
	if err := srv.Start(":" + appPort); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
