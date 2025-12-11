# E621 CSV Database Structure

## Available Files
✅ posts-2025-12-10.csv.gz
✅ tags-2025-12-10.csv.gz  
✅ tag_aliases-2025-12-10.csv.gz
✅ tag_implications-2025-12-10.csv.gz
✅ wiki_pages-2025-12-10.csv.gz
❌ pools-2025-12-10.csv.gz (not in export, may need API for this)

## CSV Schemas

### posts.csv
```
id, uploader_id, created_at, md5, source, rating, image_width, image_height, 
tag_string, locked_tags, fav_count, file_ext, parent_id, change_seq, 
approver_id, file_size, comment_count, description, duration, updated_at, 
is_deleted, is_pending, is_flagged, score, up_score, down_score, 
is_rating_locked, is_status_locked, is_note_locked
```
**Key field**: `md5` - This is what we'll use for lookups!

### tags.csv
```
id, name, category, post_count
```
**Categories** (numeric):
- 0 = general
- 1 = artist
- 3 = copyright
- 4 = character
- 5 = species
- 6 = invalid
- 7 = meta
- 8 = lore

### tag_aliases.csv
```
id, antecedent_name, consequent_name, created_at, status
```
Maps old tag names → new tag names

### tag_implications.csv
```
id, antecedent_name, consequent_name, created_at, status
```
Tag A implies Tag B (e.g., fox → canine)

## Import Strategy

1. **Posts table** - Main lookup table, index on `md5`
2. **Tags table** - For resolving tag categories
3. **Tag aliases** - For tag name resolution (optional, for future)
4. **Tag implications** - For tag expansion (optional, for future)

## Cache Database Schema

```sql
-- Main posts cache (indexed by MD5 for fast lookups)
CREATE TABLE cache_posts (
    id INTEGER PRIMARY KEY,
    md5 TEXT UNIQUE NOT NULL,
    uploader_id INTEGER,
    created_at DATETIME,
    updated_at DATETIME,
    rating TEXT,
    image_width INTEGER,
    image_height INTEGER,
    tag_string TEXT,
    locked_tags TEXT,
    fav_count INTEGER,
    file_ext TEXT,
    parent_id INTEGER,
    source TEXT,
    score INTEGER,
    up_score INTEGER,
    down_score INTEGER,
    comment_count INTEGER,
    description TEXT,
    duration REAL,
    file_size INTEGER,
    is_deleted BOOLEAN,
    is_pending BOOLEAN,
    is_flagged BOOLEAN
);

CREATE INDEX idx_cache_posts_md5 ON cache_posts(md5);

-- Tags for category lookup
CREATE TABLE cache_tags (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    category INTEGER,
    post_count INTEGER
);

CREATE INDEX idx_cache_tags_name ON cache_tags(name);

-- Metadata about the cache itself
CREATE TABLE cache_metadata (
    key TEXT PRIMARY KEY,
    value TEXT
);
-- Store: cache_date, file_source, import_date
```

## Processing Note
- Posts CSV `tag_string` contains space-separated tags
- We'll need to split this and cross-reference with `cache_tags` to get categories
- Pools info may require fallback to API (if needed at all)
