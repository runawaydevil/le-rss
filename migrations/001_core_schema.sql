CREATE TABLE IF NOT EXISTS sources (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    canonical_url TEXT NOT NULL,
    site_url TEXT,
    display_name TEXT NOT NULL,
    description TEXT,
    status TEXT DEFAULT 'active',
    last_checked_at DATETIME,
    last_success_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS feeds (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
    feed_url TEXT UNIQUE NOT NULL,
    site_url TEXT,
    format TEXT NOT NULL,
    title TEXT,
    language TEXT,
    etag TEXT,
    last_modified TEXT,
    polling_interval_minutes INTEGER DEFAULT 60,
    next_poll_at DATETIME NOT NULL,
    health_status TEXT DEFAULT 'healthy',
    error_count INTEGER DEFAULT 0,
    last_error TEXT,
    is_active BOOLEAN DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_feeds_next_poll ON feeds(next_poll_at) WHERE is_active = 1;

CREATE TABLE IF NOT EXISTS entries (
    id TEXT PRIMARY KEY,
    feed_id TEXT NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    source_id TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
    external_id TEXT NOT NULL,
    url TEXT NOT NULL,
    canonical_url TEXT,
    domain TEXT,
    title TEXT NOT NULL,
    summary TEXT,
    content_text TEXT,
    author_name TEXT,
    published_at DATETIME,
    fetched_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    image_url TEXT,
    thumbnail_path TEXT,
    favicon_url TEXT,
    reading_time_estimate INTEGER,
    raw_hash TEXT NOT NULL,
    normalized_hash TEXT NOT NULL,
    score INTEGER DEFAULT 0,
    is_read BOOLEAN DEFAULT 0,
    is_starred BOOLEAN DEFAULT 0,
    is_archived BOOLEAN DEFAULT 0,
    UNIQUE(feed_id, external_id)
);
CREATE INDEX IF NOT EXISTS idx_entries_feed_published ON entries(feed_id, published_at DESC);
CREATE INDEX IF NOT EXISTS idx_entries_score ON entries(score DESC);

CREATE TABLE IF NOT EXISTS source_metadata (
    source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
    key_value_json TEXT,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS import_jobs (
    id TEXT PRIMARY KEY,
    job_type TEXT,
    status TEXT,
    items_total INTEGER DEFAULT 0,
    items_imported INTEGER DEFAULT 0,
    items_failed INTEGER DEFAULT 0,
    error_log TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS fetch_jobs (
    id TEXT PRIMARY KEY,
    feed_id TEXT NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    status TEXT,
    items_found INTEGER,
    items_inserted INTEGER,
    items_updated INTEGER,
    response_time_ms INTEGER,
    error_message TEXT,
    started_at DATETIME,
    finished_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notifications (
    id TEXT PRIMARY KEY,
    entry_id TEXT REFERENCES entries(id) ON DELETE CASCADE,
    channel_type TEXT,
    destination TEXT,
    template_key TEXT,
    status TEXT DEFAULT 'pending',
    attempts INTEGER DEFAULT 0,
    scheduled_at DATETIME,
    sent_at DATETIME,
    last_error TEXT
);
