# E621 Locator Project Plan

## Project Overview
A Go-based tool to hash local images, query e621 API for matches, and store metadata locally.

## Architecture

### Phase 1: CLI Tool (Current Focus)
- Hash local images from import folder
- Query e621 API with MD5 hashes
- Store metadata in SQLite database
- Move matched images to organized storage

### Phase 2: Web GUI (Future)
- Web interface for browsing indexed images
- Manual metadata entry for unmatched images

## Technical Decisions

### Database
- **Type**: SQLite
- **Location**: `.e621search.sql` in current working directory
- **Matched Images**: Move to `.e621search/` folder (same directory as DB)

### Project Structure
```
cmd/
  e621search/
    main.go           # Entry point
internal/
  hasher/
    hasher.go         # MD5 hash calculation
  api/
    e621.go           # e621 API client
    models.go         # API response models
  database/
    db.go             # SQLite operations
    schema.go         # Database schema
    models.go         # Database models
  config/
    config.go         # Configuration management (.env)
```

### Image Processing Flow
1. Read images from `./import` or first CLI argument
2. Calculate MD5 hash for each image
3. Query e621 API with hash
4. If match found:
   - Store metadata in database (tags, sources, parent/child, pools)
   - Move image to `.e621search/` with hash-based name
   - Mark as processed (suffix/prefix in filename)
5. If no match: skip (for now)

### CLI Interface
- `e621search` - Process `./import` folder
- `e621search <path>` - Process specified folder
- `e621search -srv` - Start web GUI (Phase 2)
- Flag: `--dry-run` or `-n` - Don't move files, just report

### API Configuration
- API key stored in `.env` as `E621API`
- Rate limiting implemented
- User-Agent header (required by e621)

### Metadata to Store
**Primary:**
- Post ID
- Tags (all tags)
- Sources (URLs)
- Parent/Child post relations
- Pool membership

**Additional:**
- Rating
- File info (original filename, dimensions)
- Artist tags
- Upload date
- Score

### File Naming Convention
- Unprocessed: `original_name.ext`
- Processed: `{md5}.{ext}` in `.e621search/` folder
- Database tracks: original filename, hash, e621 post ID

## Implementation Steps

1. ✅ Create project structure
2. ⬜ Set up configuration management (.env)
3. ⬜ Implement database schema and operations
4. ⬜ Create MD5 hasher
5. ⬜ Build e621 API client
6. ⬜ Implement CLI argument parsing
7. ⬜ Create main processing loop
8. ⬜ Add rate limiting
9. ⬜ Test with sample images
10. ⬜ Add dry-run mode

## Notes
- e621 requires User-Agent header in format: "ProjectName/Version (by username on e621)"
- API documentation reference: `.reference/e621-api/`
- Rate limit: Be conservative, check e621 API docs for limits
