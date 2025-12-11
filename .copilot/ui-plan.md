# UI Implementation Plan

## Web UI (Primary)
**Tech Stack:**
- Backend: Go net/http with html/template
- Frontend: Vanilla JS + minimal CSS
- Features: Gallery view, tag browsing, search, management

**Priority Order:**
1. Gallery View - Grid layout with thumbnails, pagination
2. Tag Browsing - Browse by tag categories, tag cloud
3. Search - Full-text search on tags, ratings, scores
4. Management - Upload, edit, delete posts

**Routes:**
- `/` - Home/Gallery view
- `/post/:id` - Individual post detail
- `/tags` - Tag browser
- `/search` - Search interface
- `/api/*` - JSON API endpoints
- `/upload` - Upload new content
- `/manage` - Management interface

**Database Queries Needed:**
- Get posts with pagination
- Get post by ID with all tags
- Search posts by tags
- Get tag list with counts
- Get tag by category
- Insert/Update/Delete operations

## TUI (Secondary)
**Tech Stack:**
- bubbletea (charm.sh) - Modern Go TUI framework
- bubbles (components)
- lipgloss (styling)

**Features:**
1. Data management (import status, cache updates)
2. Basic viewing (if terminal supports images - kitty/iterm2)
3. Stats dashboard
4. Database operations

**Views:**
- Dashboard - Stats, recent imports
- Import Manager - Trigger imports, view progress
- Cache Manager - Update cache, check status
- Database Browser - View posts, tags (table view)

## Implementation Steps

### Phase 1: Core Web Server
1. Create web server package (`internal/web/`)
2. Set up routing and basic handlers
3. Create base HTML templates
4. Serve static files (CSS, JS)

### Phase 2: Gallery View
1. Add database queries for pagination
2. Create gallery template with grid layout
3. Add thumbnail serving (resize on-the-fly or pre-generate)
4. Implement infinite scroll or pagination

### Phase 3: Post Detail View
1. Query post with all metadata
2. Display full image, tags, sources, ratings
3. Link to e621 post
4. Show relationships (parent/children)

### Phase 4: Tag Browsing
1. Query tags by category
2. Display tag cloud or categorized list
3. Click tag to filter gallery
4. Show tag counts

### Phase 5: Search
1. Add search query parsing
2. Support tag combinations (AND/OR/NOT)
3. Filter by rating, score, date
4. Display results in gallery format

### Phase 6: Management
1. Upload form (file + optional e621 URL)
2. Edit post metadata
3. Delete posts (with file removal)
4. Manual tagging

### Phase 7: TUI
1. Set up bubbletea application
2. Create dashboard view
3. Add import management
4. Add database browser

## File Structure
```
internal/
├── web/
│   ├── server.go          # HTTP server setup
│   ├── handlers.go        # Request handlers
│   ├── api.go            # JSON API endpoints
│   ├── middleware.go     # Middleware (logging, etc)
│   └── templates/
│       ├── base.html     # Base template
│       ├── gallery.html  # Gallery view
│       ├── post.html     # Post detail
│       ├── tags.html     # Tag browser
│       └── search.html   # Search interface
├── tui/
│   ├── app.go           # TUI application
│   ├── dashboard.go     # Dashboard view
│   ├── import.go        # Import manager
│   └── browser.go       # Database browser
└── database/
    └── queries.go       # Additional queries for UI
```
