package domain

import "time"

// Source represents a logical source of content (e.g. a website, YouTube channel)
type Source struct {
	ID            string     `db:"id" json:"id"`
	Type          string     `db:"type" json:"type"`
	CanonicalURL  string     `db:"canonical_url" json:"canonical_url"`
	SiteURL       *string    `db:"site_url" json:"site_url"`
	DisplayName   string     `db:"display_name" json:"display_name"`
	Description   *string    `db:"description" json:"description"`
	Status        string     `db:"status" json:"status"` // active, paused, archived
	LastCheckedAt *time.Time `db:"last_checked_at" json:"last_checked_at"`
	LastSuccessAt *time.Time `db:"last_success_at" json:"last_success_at"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
}

// Feed represents a concrete feed tied to a Source
type Feed struct {
	ID                     string     `db:"id" json:"id"`
	SourceID               string     `db:"source_id" json:"source_id"`
	FeedURL                string     `db:"feed_url" json:"feed_url"`
	SiteURL                *string    `db:"site_url" json:"site_url"`
	Format                 string     `db:"format" json:"format"` // rss, atom, json...
	Title                  *string    `db:"title" json:"title"`
	Language               *string    `db:"language" json:"language"`
	ETag                   *string    `db:"etag" json:"etag"`
	LastModified           *string    `db:"last_modified" json:"last_modified"`
	PollingIntervalMinutes int        `db:"polling_interval_minutes" json:"polling_interval_minutes"`
	NextPollAt             time.Time  `db:"next_poll_at" json:"next_poll_at"`
	HealthStatus           string     `db:"health_status" json:"health_status"`
	ErrorCount             int        `db:"error_count" json:"error_count"`
	LastError              *string    `db:"last_error" json:"last_error"`
	IsActive               bool       `db:"is_active" json:"is_active"`
	FaviconURL             *string    `db:"favicon_url" json:"favicon_url"`
	CreatedAt              time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt              time.Time  `db:"updated_at" json:"updated_at"`
}

// Entry represents a single item from a feed
type Entry struct {
	ID                  string     `db:"id" json:"id"`
	FeedID              string     `db:"feed_id" json:"feed_id"`
	SourceID            string     `db:"source_id" json:"source_id"`
	ExternalID          string     `db:"external_id" json:"external_id"`
	URL                 string     `db:"url" json:"url"`
	CanonicalURL        *string    `db:"canonical_url" json:"canonical_url"`
	Domain              *string    `db:"domain" json:"domain"`
	Title               string     `db:"title" json:"title"`
	Summary             *string    `db:"summary" json:"summary"`
	ContentText         *string    `db:"content_text" json:"content_text"`
	ContentHTML         *string    `db:"content_html" json:"content_html"`
	AuthorName          *string    `db:"author_name" json:"author_name"`
	PublishedAt         *time.Time `db:"published_at" json:"published_at"`
	FetchedAt           time.Time  `db:"fetched_at" json:"fetched_at"`
	ImageURL            *string    `db:"image_url" json:"image_url"`
	ThumbnailPath       *string    `db:"thumbnail_path" json:"thumbnail_path"`
	FaviconURL          *string    `db:"favicon_url" json:"favicon_url"`
	ReadingTimeEstimate *int       `db:"reading_time_estimate" json:"reading_time_estimate"`
	RawHash             string     `db:"raw_hash" json:"raw_hash"`
	NormalizedHash      string     `db:"normalized_hash" json:"normalized_hash"`
	Score               int        `db:"score" json:"score"`
	IsRead              bool       `db:"is_read" json:"is_read"`
	IsStarred           bool       `db:"is_starred" json:"is_starred"`
	IsArchived          bool       `db:"is_archived" json:"is_archived"`
}

// RawEntry represents a parsed item before being persisted and deduplicated
type RawEntry struct {
	ExternalID  string
	URL         string
	Title       string
	Summary     *string
	ContentHTML *string
	Author      *string
	PublishedAt *time.Time
	ImageURL    *string
	Language    *string
}

// FetchResult represents the result of picking data from a feed via an adapter
type FetchResult struct {
	Entries  []RawEntry
	ETag     *string
	Modified *string
}

// FeedCandidate represents a discovered feed from a domain parsing
type FeedCandidate struct {
	URL    string
	Format string
	Title  string
	Score  int
}
