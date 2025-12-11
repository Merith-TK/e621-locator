# Database Export Implementation - CONFIRMED DESIGN

## Design Decisions (Confirmed)

### 1. Initial Setup
- Check user's Downloads folder first (`%USERPROFILE%\Downloads` / `$HOME/Downloads`)
- Copy & extract if files exist (save bandwidth/time)
- Fall back to downloading if not found

### 2. Cache Storage
- **Separate `e621_cache.db` file** - keeps e621 data separate from user data
- Users can share/reuse cache without their personal image data
- Located in project directory alongside `.e621search.sql`

### 3. File Handling
- CSV files are at root of .gz (no subdirectories)
- Source files in: `.reference/db_dumps/`
- Downloaded from user's Downloads if available
- Size: ~1.5GB compressed → ~6GB extracted
- **Smart approach**: Import to SQLite, then delete CSVs to save space

### 4. Cache Staleness
- Show notice if cache > 30 days old
- **Non-blocking** - program continues to run
- User can update cache manually when convenient

### 5. API Fallback
- **Explicit opt-in only** via flag (e.g., `--use-api`)
- Requirements (ALL must be met):
  - Cache must be up-to-date (< 30 days)
  - E621API credentials must be configured
  - User explicitly enables API mode
- Use for posts not in cache (newly uploaded)

## File Structure
```
.
├── .e621search.sql          # User's local image database
├── e621_cache.db            # E621 database cache (shareable)
├── .e621search/             # Matched images
└── .reference/
    └── db_dumps/            # CSV extracts (deleted after import)
```

## CSV Files to Process
1. `posts-2025-12-10.csv.gz` - Main post data with MD5 hashes
2. `tags-2025-12-10.csv.gz` - Tag definitions
3. `tag_aliases-2025-12-10.csv.gz` - Tag aliases
4. `tag_implications-2025-12-10.csv.gz` - Tag implications  
5. `pools-2025-12-10.csv.gz` - Pool information

## Implementation Flow
1. On startup: Check if `e621_cache.db` exists
2. If not: 
   - Check Downloads folder for CSV.gz files (today's date or recent)
   - Copy to `.reference/db_dumps/` if found
   - Extract .gz files
   - Import CSVs to `e621_cache.db`
   - Delete CSV files (keep .gz for re-import if needed)
3. Check cache age, warn if stale
4. Process images using cache lookups

## Next: Examine CSV Structure
Need to look at the actual CSV files to understand columns/structure for proper import.
