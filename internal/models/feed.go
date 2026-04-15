package models

import "time"

type User struct {
	ID           int64     `db:"id"`
	Username     string    `db:"username"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}

type Feed struct {
	ID                int64      `db:"id"`
	UserID            int64      `db:"user_id"`
	URL               string     `db:"url"`
	SiteURL           string     `db:"site_url"`
	Title             string     `db:"title"`
	FeedType          string     `db:"feed_type"`
	FaviconURL        string     `db:"favicon_url"`
	FolderID          *int64     `db:"folder_id"`
	LastFetchedAt     *time.Time `db:"last_fetched_at"`
	ErrorCount        int        `db:"error_count"`
	Active            bool       `db:"active"`
	CreatedAt         time.Time  `db:"created_at"`
}

type Item struct {
	ID          int64     `db:"id"`
	FeedID      int64     `db:"feed_id"`
	GUID        string    `db:"guid"`
	URL         string    `db:"url"`
	Title       string    `db:"title"`
	Summary     string    `db:"summary"`
	Content     string    `db:"content"`
	Author      string    `db:"author"`
	PublishedAt time.Time `db:"published_at"`
	CreatedAt   time.Time `db:"created_at"`
	ImageURL    *string   `db:"image_url"`
	
	// JOIN fields often used in queries
	FeedTitle      string `db:"feed_title"`
	FeedFaviconURL string `db:"feed_favicon_url"`
}

type UserItemState struct {
	UserID  int64     `db:"user_id"`
	ItemID  int64     `db:"item_id"`
	IsRead  bool      `db:"is_read"`
	IsSaved bool      `db:"is_saved"`
	ReadAt  *time.Time `db:"read_at"`
}
