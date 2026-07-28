CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  provider TEXT NOT NULL CHECK (provider IN ('google', 'github')),
  provider_user_id TEXT NOT NULL,
  email TEXT NOT NULL,
  display_name TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  UNIQUE (provider, provider_user_id)
);

CREATE TABLE IF NOT EXISTS photos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  uploader_id INTEGER NOT NULL REFERENCES users(id),
  title TEXT NOT NULL,
  location TEXT NOT NULL,
  taken_on TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  r2_key TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_photos_title ON photos(title);
CREATE INDEX IF NOT EXISTS idx_photos_location ON photos(location);
CREATE INDEX IF NOT EXISTS idx_photos_taken_on ON photos(taken_on);

CREATE TABLE IF NOT EXISTS videos (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  uploader_id INTEGER NOT NULL REFERENCES users(id),
  title TEXT NOT NULL,
  location TEXT NOT NULL,
  taken_on TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  stream_uid TEXT NOT NULL UNIQUE,
  stream_status TEXT NOT NULL DEFAULT 'pending' CHECK (stream_status IN ('pending', 'ready', 'error')),
  created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_videos_title ON videos(title);
CREATE INDEX IF NOT EXISTS idx_videos_location ON videos(location);
CREATE INDEX IF NOT EXISTS idx_videos_taken_on ON videos(taken_on);
