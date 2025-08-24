package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Document struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	Content   string    `json:"content" gorm:"type:text"`
	Summary   string    `json:"summary" gorm:"type:text"`
	Author    string    `json:"author"`
	Tags      []string  `json:"tags" gorm:"serializer:json"`
	Category  string    `json:"category"`
	FileType  string    `json:"file_type"`
	FileSize  int64     `json:"file_size"`
	FilePath  string    `json:"file_path"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type DocumentRequest struct {
	Title    string   `json:"title" binding:"required"`
	Content  string   `json:"content"`
	Summary  string   `json:"summary"`
	Author   string   `json:"author"`
	Tags     []string `json:"tags"`
	Category string   `json:"category"`
}

type DocumentResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content,omitempty"`
	Summary   string    `json:"summary"`
	Author    string    `json:"author"`
	Tags      []string  `json:"tags"`
	Category  string    `json:"category"`
	FileType  string    `json:"file_type"`
	FileSize  int64     `json:"file_size"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SearchRequest struct {
	Query     string            `json:"query" form:"query"`
	Category  string            `json:"category,omitempty" form:"category"`
	Author    string            `json:"author,omitempty" form:"author"`
	Tags      []string          `json:"tags,omitempty" form:"tags"`
	FileType  string            `json:"file_type,omitempty" form:"file_type"`
	DateFrom  *time.Time        `json:"date_from,omitempty" form:"date_from"`
	DateTo    *time.Time        `json:"date_to,omitempty" form:"date_to"`
	Size      int               `json:"size,omitempty" form:"size"`
	From      int               `json:"from,omitempty" form:"from"`
	Highlight bool              `json:"highlight,omitempty" form:"highlight"`
	Filters   map[string]interface{} `json:"filters,omitempty"`
	Sort      []SortField       `json:"sort,omitempty"`
}

type SortField struct {
	Field string `json:"field"`
	Order string `json:"order"` // asc, desc
}

type SearchResponse struct {
	Total     int64              `json:"total"`
	Documents []DocumentResponse `json:"documents"`
	Took      int64              `json:"took"`
	MaxScore  *float64           `json:"max_score,omitempty"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
}

type AdvancedSearchRequest struct {
	Must     []QueryClause `json:"must,omitempty"`
	Should   []QueryClause `json:"should,omitempty"`
	MustNot  []QueryClause `json:"must_not,omitempty"`
	Filter   []QueryClause `json:"filter,omitempty"`
	Size     int           `json:"size,omitempty"`
	From     int           `json:"from,omitempty"`
	Sort     []SortField   `json:"sort,omitempty"`
	Aggs     map[string]interface{} `json:"aggs,omitempty"`
}

type QueryClause struct {
	Type   string                 `json:"type"`   // match, term, range, wildcard, fuzzy
	Field  string                 `json:"field"`
	Value  interface{}            `json:"value"`
	Params map[string]interface{} `json:"params,omitempty"`
}

type SearchSuggestion struct {
	Text    string  `json:"text"`
	Score   float64 `json:"score"`
	Options []SuggestionOption `json:"options"`
}

type SuggestionOption struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
}

type SearchLog struct {
	ID           string                 `json:"id" gorm:"primaryKey"`
	Query        string                 `json:"query"`
	UserID       string                 `json:"user_id"`
	ResultsCount int                    `json:"results_count"`
	ResponseTime int64                  `json:"response_time"` // milliseconds
	Timestamp    time.Time              `json:"timestamp" gorm:"autoCreateTime"`
	Filters      map[string]interface{} `json:"filters" gorm:"serializer:json"`
}

type PopularSearch struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type SearchTrend struct {
	Query     string    `json:"query"`
	Count     int64     `json:"count"`
	Timestamp time.Time `json:"timestamp"`
}

type PerformanceStats struct {
	TotalSearches   int64   `json:"total_searches"`
	AverageResponse float64 `json:"average_response_time"`
	SlowQueries     int64   `json:"slow_queries"`
	ErrorRate       float64 `json:"error_rate"`
}

type FacetResult struct {
	Categories []FacetBucket `json:"categories"`
	Authors    []FacetBucket `json:"authors"`
	FileTypes  []FacetBucket `json:"file_types"`
	Tags       []FacetBucket `json:"tags"`
}

type FacetBucket struct {
	Key      string `json:"key"`
	DocCount int64  `json:"doc_count"`
}

type UploadRequest struct {
	Title    string   `json:"title"`
	Author   string   `json:"author"`
	Tags     []string `json:"tags"`
	Category string   `json:"category"`
}

type UploadResponse struct {
	DocumentID string `json:"document_id"`
	Message    string `json:"message"`
}

func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

func (d *Document) ToResponse(includeContent bool) DocumentResponse {
	resp := DocumentResponse{
		ID:        d.ID,
		Title:     d.Title,
		Summary:   d.Summary,
		Author:    d.Author,
		Tags:      d.Tags,
		Category:  d.Category,
		FileType:  d.FileType,
		FileSize:  d.FileSize,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}

	if includeContent {
		resp.Content = d.Content
	}

	return resp
}

func (s *SearchLog) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	return nil
}