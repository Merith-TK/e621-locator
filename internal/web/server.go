package web

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/Merith-TK/e621-locator/internal/database"
)

//go:embed templates/* static/*
var content embed.FS

// Server represents the web server
type Server struct {
	db        *database.DB
	templates *template.Template
	addr      string
	imagePath string
}

// NewServer creates a new web server
func NewServer(db *database.DB, addr string, imagePath string) (*Server, error) {
	// Create template functions
	funcMap := template.FuncMap{
		"fileExt": filepath.Ext,
	}

	// Parse templates with functions
	templates, err := template.New("").Funcs(funcMap).ParseFS(content, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Server{
		db:        db,
		templates: templates,
		addr:      addr,
		imagePath: imagePath,
	}, nil
}

// Start starts the web server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.FileServer(http.FS(content)))

	// Image files
	mux.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.Dir(s.imagePath))))

	// Routes - order matters! More specific routes first
	mux.HandleFunc("/tags", s.handleTags)
	mux.HandleFunc("/search", s.handleSearch)
	mux.HandleFunc("/post/", s.handlePost)
	mux.HandleFunc("/api/posts", s.handleAPIPosts)
	mux.HandleFunc("/api/post/", s.handleAPIPost)
	mux.HandleFunc("/", s.handleGallery) // Catch-all, must be last

	log.Printf("Starting web server on %s", s.addr)
	return http.ListenAndServe(s.addr, s.loggingMiddleware(mux))
}

// loggingMiddleware logs all HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// handleGallery shows the main gallery view
func (s *Server) handleGallery(w http.ResponseWriter, r *http.Request) {
	// Only handle exact "/" path, not all paths
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	log.Printf("handleGallery called")

	// Get pagination params
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	limit := 50
	offset := (page - 1) * limit

	log.Printf("Fetching posts: limit=%d, offset=%d", limit, offset)

	// Get posts
	posts, err := s.db.GetPostsPaginated(limit, offset)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		log.Printf("Error loading posts: %v", err)
		return
	}

	log.Printf("Loaded %d posts", len(posts))

	// Get total count for pagination
	totalCount, err := s.db.GetTotalPostCount()
	if err != nil {
		http.Error(w, "Failed to count posts", http.StatusInternalServerError)
		log.Printf("Error counting posts: %v", err)
		return
	}

	totalPages := (totalCount + limit - 1) / limit

	log.Printf("Total count: %d, Total pages: %d", totalCount, totalPages)

	data := map[string]interface{}{
		"Title":      "Gallery",
		"Posts":      posts,
		"Page":       page,
		"TotalPages": totalPages,
		"HasPrev":    page > 1,
		"HasNext":    page < totalPages,
		"PrevPage":   page - 1,
		"NextPage":   page + 1,
	}

	log.Printf("Executing template with %d posts", len(posts))

	if err := s.templates.ExecuteTemplate(w, "gallery.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		log.Printf("Error rendering template: %v", err)
		return
	}

	log.Printf("Template rendered successfully")
}

// handlePost shows a single post detail page
func (s *Server) handlePost(w http.ResponseWriter, r *http.Request) {
	// Extract post ID from URL (now a string)
	postID := r.URL.Path[len("/post/"):]
	if postID == "" {
		http.NotFound(w, r)
		return
	}

	// Get post with tags
	post, err := s.db.GetPostByIDWithTags(postID)
	if err != nil {
		http.Error(w, "Failed to load post", http.StatusInternalServerError)
		log.Printf("Error loading post: %v", err)
		return
	}

	if post == nil {
		http.NotFound(w, r)
		return
	}

	// Group tags by category
	tagsByCategory := make(map[int][]database.Tag)
	for _, tag := range post.Tags {
		tagsByCategory[tag.Category] = append(tagsByCategory[tag.Category], tag)
	}

	// Sort tags alphabetically within each category
	for category := range tagsByCategory {
		sort.Slice(tagsByCategory[category], func(i, j int) bool {
			return tagsByCategory[category][i].Name < tagsByCategory[category][j].Name
		})
	}

	data := map[string]interface{}{
		"Title":          fmt.Sprintf("Post #%s", postID),
		"Post":           post,
		"TagsByCategory": tagsByCategory,
	}

	if err := s.templates.ExecuteTemplate(w, "post.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		log.Printf("Error rendering template: %v", err)
	}
}

// handleTags shows the tag browser
func (s *Server) handleTags(w http.ResponseWriter, r *http.Request) {
	// Get popular tags
	popularTags, err := s.db.GetPopularTags(100)
	if err != nil {
		http.Error(w, "Failed to load tags", http.StatusInternalServerError)
		log.Printf("Error loading tags: %v", err)
		return
	}

	// Group tags by category
	tagsByCategory := make(map[int][]database.TagWithCount)
	for _, tag := range popularTags {
		tagsByCategory[tag.Category] = append(tagsByCategory[tag.Category], tag)
	}

	data := map[string]interface{}{
		"Title":          "Tags",
		"TagsByCategory": tagsByCategory,
		"Categories": map[int]string{
			0: "General",
			1: "Artist",
			3: "Copyright",
			4: "Character",
			5: "Species",
			6: "Invalid",
			7: "Meta",
			8: "Lore",
		},
	}

	if err := s.templates.ExecuteTemplate(w, "tags.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		log.Printf("Error rendering template: %v", err)
	}
}

// handleSearch handles search requests
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	rating := r.URL.Query().Get("rating")
	minScoreStr := r.URL.Query().Get("min_score")

	minScore := 0
	if minScoreStr != "" {
		if parsed, err := strconv.Atoi(minScoreStr); err == nil {
			minScore = parsed
		}
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	limit := 50
	offset := (page - 1) * limit

	// Parse tags from query
	var tagNames []string
	if query != "" {
		// Simple space-separated tag parsing for now
		// TODO: Support advanced syntax like tag1 AND tag2, -excluded_tag, etc.
		tagNames = splitTags(query)
	}

	// Search posts
	posts, err := s.db.SearchPosts(tagNames, rating, minScore, limit, offset)
	if err != nil {
		http.Error(w, "Failed to search posts", http.StatusInternalServerError)
		log.Printf("Error searching posts: %v", err)
		return
	}

	data := map[string]interface{}{
		"Title":    "Search Results",
		"Posts":    posts,
		"Query":    query,
		"Rating":   rating,
		"MinScore": minScore,
		"Page":     page,
	}

	if err := s.templates.ExecuteTemplate(w, "search.html", data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		log.Printf("Error rendering template: %v", err)
	}
}

// splitTags splits a query string into individual tags
func splitTags(query string) []string {
	// Simple implementation - just split by spaces
	// TODO: Handle quoted tags, special operators, etc.
	var tags []string
	for _, tag := range filepath.SplitList(query) {
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// API handlers (return JSON)

func (s *Server) handleAPIPosts(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement JSON API for posts
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"error":"not implemented"}`)
}

func (s *Server) handleAPIPost(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement JSON API for single post
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"error":"not implemented"}`)
}
