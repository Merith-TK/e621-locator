# Final Architecture Design

## Two-Database System

### `e621_cache.db` (Temporary Lookup Database)
- **Purpose**: Translation dictionary during import
- **Contents**: Full e621 database dump (posts, tags, pools, etc.)
- **Lifecycle**: 
  - Created on first run or --update-cache
  - Used for MD5 lookups during image processing
  - Can be deleted after import (optional)
  - Regenerated when needed
- **Size**: ~5.5GB

### `.e621search.sql` (Your Standalone Collection)
- **Purpose**: Your personal image collection database
- **Contents**:
  - **Full metadata tables** (copied from cache): tags, pools, tag_aliases, tag_implications
  - **Your data**: posts, post_tags, sources, relationships (only for YOUR images)
- **Lifecycle**: Persistent, grows with your collection
- **Independence**: Fully standalone, doesn't need cache.db
- **Use cases**: 
  - Browse your collection
  - Manual entries for non-e621 images
  - Share database without needing cache
- **Size**: ~70MB metadata + your posts

## Import Process Flow

```
1. First Run / --update-cache:
   ↓
   Check Downloads folder for CSV.gz files
   ↓
   Copy to .reference/db_dumps/
   ↓
   Extract .gz → CSV
   ↓
   Import to e621_cache.db
   ↓
   Copy metadata tables → .e621search.sql
   ↓
   Clean up CSV files (keep .gz)

2. Process Images:
   ↓
   Hash image (MD5)
   ↓
   Lookup in e621_cache.db posts table
   ↓
   If found:
     - Parse tag_string
     - Resolve tag IDs from .e621search.sql
     - Insert post + relations into .e621search.sql
     - Move file to .e621search/
```

## Database Schemas

### `.e621search.sql` Structure

```sql
-- METADATA TABLES (copied from e621_cache, full tables ~70MB)
CREATE TABLE tags (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE NOT NULL,
    category INTEGER,  -- 0=general, 1=artist, 3=copyright, 4=character, 5=species, etc.
    post_count INTEGER
);

CREATE TABLE pools (
    id INTEGER PRIMARY KEY,
    name TEXT,
    description TEXT,
    post_count INTEGER,
    -- Add other pool fields as needed
);

CREATE TABLE tag_aliases (
    id INTEGER PRIMARY KEY,
    antecedent_name TEXT,  -- Old name
    consequent_name TEXT,  -- New name
    status TEXT
);

CREATE TABLE tag_implications (
    id INTEGER PRIMARY KEY,
    antecedent_name TEXT,  -- Tag that implies
    consequent_name TEXT,  -- Tag that is implied
    status TEXT
);

-- YOUR DATA (filtered, only your images)
CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    e621_post_id INTEGER UNIQUE,
    md5_hash TEXT UNIQUE NOT NULL,
    original_filename TEXT,
    local_path TEXT,
    rating TEXT,
    score INTEGER,
    fav_count INTEGER,
    uploader_id INTEGER,
    description TEXT,
    comment_count INTEGER,
    created_at DATETIME,
    updated_at DATETIME,
    indexed_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE post_tags (
    post_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, tag_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags(id)
);

CREATE TABLE post_sources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    url TEXT NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
);

CREATE TABLE post_pools (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    pool_id INTEGER NOT NULL,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (pool_id) REFERENCES pools(id)
);

CREATE TABLE relationships (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    parent_id INTEGER,
    child_id INTEGER,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
);
```

## Future Features (LATER)

### Terminal UI (Bubble Tea)
- Rich TUI for browsing collection
- Image/video preview in terminal (if supported)
- Media types:
  - Images (jpg, png, gif, webp)
  - Videos (mp4, webm)
  - Animations (gif)
  - SWF (with flashplayer, LATER LATER)
- Library: https://github.com/charmbracelet/bubbletea

**Priority**: NOT NOW - Focus on core functionality first

## Current Sprint Tasks

1. ✅ Create cache system
2. ⬜ Update database schema for .e621search.sql
3. ⬜ Add metadata copy functionality
4. ⬜ Update main.go to use cache lookups
5. ⬜ Test with real data
6. ⬜ Build and run
