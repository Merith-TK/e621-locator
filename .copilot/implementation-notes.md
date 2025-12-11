# Current Implementation Notes

## Session Started: 2025-12-10

### MAJOR DESIGN CHANGE: Database Export Approach
✅ Switched from API-based lookups to e621 database exports
- Much faster (no rate limiting)
- Works offline
- Can process 20k images in seconds instead of hours
- ~1.5GB compressed, ~6GB extracted (converted to SQLite for efficiency)

### Project Requirements Confirmed:
1. ✅ SQLite database: `.e621search.sql` in CWD (user data)
2. ✅ Cache database: `e621_cache.db` in CWD (e621 data, shareable)
3. ✅ Matched images folder: `.e621search/` in CWD
4. ✅ Import from: `./import` or first CLI argument
5. ✅ E621 API key from `.env` file as `E621API` (for fallback only)
6. ✅ Main entry point: `cmd/e621search/main.go`

### Implementation Progress:
✅ Config package
✅ Database package (user data)
✅ Hasher package
✅ API client (for fallback)
✅ Cache package (e621 database)
  ✅ Cache database schema
  ✅ CSV importer
  ✅ Cache manager (lifecycle)
⬜ Update main.go to use cache
⬜ Add --update-cache flag
⬜ Add --use-api flag for fallback
⬜ Testing

### Cache System Details:
- Files stored in `.reference/db_dumps/`
- Auto-copies from Downloads folder if available
- Extracts .gz files
- Imports to `e621_cache.db`
- Cleans up CSV files after import (keeps .gz)
- Warns if cache >30 days old (non-blocking)

### API Fallback (Explicit opt-in):
- Flag: `--use-api`
- Requirements:
  - Cache must be <30 days old
  - E621API credentials configured
  - User explicitly enables flag
- Use case: Posts not in cache (newly uploaded)

### Next Steps:
1. Update main.go to use cache lookups
2. Add cache initialization on first run
3. Add --update-cache command
4. Test with real data
5. Build and test executable

