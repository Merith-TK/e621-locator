package api

import "time"

// PostResponse is the response from the e621 posts API
type PostResponse struct {
	Posts []Post `json:"posts"`
}

// Post represents an e621 post
type Post struct {
	ID            int64            `json:"id"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	File          FileInfo         `json:"file"`
	Preview       PreviewInfo      `json:"preview"`
	Sample        SampleInfo       `json:"sample"`
	Score         ScoreInfo        `json:"score"`
	Tags          TagsInfo         `json:"tags"`
	LockedTags    []string         `json:"locked_tags"`
	ChangeSeq     int64            `json:"change_seq"`
	Flags         FlagsInfo        `json:"flags"`
	Rating        string           `json:"rating"`
	FavCount      int              `json:"fav_count"`
	Sources       []string         `json:"sources"`
	Pools         []int64          `json:"pools"`
	Relationships RelationshipInfo `json:"relationships"`
	ApproverID    *int64           `json:"approver_id"`
	UploaderID    int64            `json:"uploader_id"`
	Description   string           `json:"description"`
	CommentCount  int              `json:"comment_count"`
	IsFavorited   bool             `json:"is_favorited"`
	HasNotes      bool             `json:"has_notes"`
	Duration      *float64         `json:"duration"`
	UploaderName  string           `json:"uploader_name"`
}

// FileInfo contains file information
type FileInfo struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Ext    string `json:"ext"`
	Size   int64  `json:"size"`
	MD5    string `json:"md5"`
	URL    string `json:"url"`
}

// PreviewInfo contains preview image information
type PreviewInfo struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	URL    string `json:"url"`
}

// SampleInfo contains sample image information
type SampleInfo struct {
	Has    bool   `json:"has"`
	Height *int   `json:"height"`
	Width  *int   `json:"width"`
	URL    string `json:"url"`
}

// ScoreInfo contains score information
type ScoreInfo struct {
	Up    int `json:"up"`
	Down  int `json:"down"`
	Total int `json:"total"`
}

// TagsInfo contains categorized tags
type TagsInfo struct {
	General     []string `json:"general"`
	Artist      []string `json:"artist"`
	Copyright   []string `json:"copyright"`
	Character   []string `json:"character"`
	Species     []string `json:"species"`
	Invalid     []string `json:"invalid"`
	Meta        []string `json:"meta"`
	Lore        []string `json:"lore"`
	Contributor []string `json:"contributor"`
}

// FlagsInfo contains post flags
type FlagsInfo struct {
	Pending      bool `json:"pending"`
	Flagged      bool `json:"flagged"`
	NoteLocked   bool `json:"note_locked"`
	StatusLocked bool `json:"status_locked"`
	RatingLocked bool `json:"rating_locked"`
	Deleted      bool `json:"deleted"`
}

// RelationshipInfo contains post relationship information
type RelationshipInfo struct {
	ParentID          *int64  `json:"parent_id"`
	HasChildren       bool    `json:"has_children"`
	HasActiveChildren bool    `json:"has_active_children"`
	Children          []int64 `json:"children"`
}
