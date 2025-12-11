# Database Export Approach - Implementation Plan

## New Strategy Overview
Instead of querying the e621 API for each file (slow, rate-limited), we'll:
1. Download e621's full database exports (CSV files, ~1.5GB total)
2. Convert them to a local SQLite cache for fast querying
3. Look up file hashes locally
4. Refresh cache monthly (or on demand)

## Database Export Files
Available from e621.net/db_export/:
- `posts-YYYY-MM-DD.csv.gz` - Main post data (IDs, MD5s, tags, etc.)
- `tags-YYYY-MM-DD.csv.gz` - Tag definitions
- `tag_aliases-YYYY-MM-DD.csv.gz` - Tag alias mappings
- `tag_implications-YYYY-MM-DD.csv.gz` - Tag implications
- `pools-YYYY-MM-DD.csv.gz` - Pool information

## Implementation Questions to Ask User:

1. **Initial Setup**: Should we copy the files from your Downloads folder for the first run, or download them fresh?

2. **Cache Location**: Where should we store the cache?
   - `e621_cache/` folder next to the database?
   - Keep original CSV.gz files or just the converted SQLite?

3. **Data Format**: What's the best format for the local cache?
   - Option A: Import CSVs into our main `.e621search.sql` database (simpler, one DB)
   - Option B: Separate `e621_cache.db` file (keeps user data separate from e621 data)
   - Option C: Keep as CSV and parse on-the-fly (slower but simpler)

4. **Update Strategy**: How should cache updates work?
   - Auto-check on startup if cache is > 30 days old?
   - Manual `e621search --update-cache` command?
   - Prompt user when cache is stale?

5. **CSV Fields**: Need to examine the CSV structure - do you want me to look at your downloaded files to see what columns are available?

## Advantages of This Approach:
✅ No rate limiting issues
✅ Much faster lookups (local SQLite queries)
✅ Works offline after initial download
✅ Can batch process thousands of images quickly
✅ Still get full metadata

## Implementation Steps:
1. Create cache manager package
2. Download/extract CSV.gz files
3. Parse CSV and import to SQLite cache
4. Update hash lookup to query cache instead of API
5. Add cache refresh logic
6. Keep API client for edge cases (newly uploaded posts not in cache)

## File Structure:
```
internal/
  cache/
    downloader.go  # Download CSV.gz files
    importer.go    # Import CSV to SQLite
    manager.go     # Cache lifecycle management
    schema.go      # Cache database schema
```

What are your preferences for the questions above?
