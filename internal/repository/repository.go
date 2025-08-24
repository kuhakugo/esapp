package repository

import (
	"context"

	"esapp/internal/domain"
	"esapp/internal/elasticsearch"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.Document) error
	GetByID(ctx context.Context, id string) (*domain.Document, error)
	Update(ctx context.Context, doc *domain.Document) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*domain.Document, error)
}

type SearchRepository interface {
	IndexDocument(ctx context.Context, doc *domain.Document) error
	SearchDocuments(ctx context.Context, req *domain.SearchRequest) (*domain.SearchResponse, error)
	AdvancedSearch(ctx context.Context, req *domain.AdvancedSearchRequest) (*domain.SearchResponse, error)
	GetSuggestions(ctx context.Context, query string) ([]*domain.SearchSuggestion, error)
	FacetedSearch(ctx context.Context, req *domain.SearchRequest) (*domain.FacetResult, error)
	DeleteFromIndex(ctx context.Context, documentID string) error
}

type AnalyticsRepository interface {
	LogSearch(ctx context.Context, log *domain.SearchLog) error
	GetPopularSearches(ctx context.Context, limit int) ([]*domain.PopularSearch, error)
	GetSearchTrends(ctx context.Context, days int) ([]*domain.SearchTrend, error)
	GetPerformanceStats(ctx context.Context) (*domain.PerformanceStats, error)
}

type Repositories struct {
	Document  DocumentRepository
	Search    SearchRepository
	Analytics AnalyticsRepository
}

func NewRepositories(db *gorm.DB, esClient *elasticsearch.Client, redisClient *redis.Client) *Repositories {
	return &Repositories{
		Document:  NewDocumentRepository(db),
		Search:    NewSearchRepository(esClient),
		Analytics: NewAnalyticsRepository(db, esClient),
	}
}

// 文档仓储实现
type documentRepository struct {
	db *gorm.DB
}

func NewDocumentRepository(db *gorm.DB) DocumentRepository {
	// 自动迁移
	db.AutoMigrate(&domain.Document{})
	return &documentRepository{db: db}
}

func (r *documentRepository) Create(ctx context.Context, doc *domain.Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *documentRepository) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	var doc domain.Document
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *documentRepository) Update(ctx context.Context, doc *domain.Document) error {
	return r.db.WithContext(ctx).Save(doc).Error
}

func (r *documentRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Document{}).Error
}

func (r *documentRepository) List(ctx context.Context, limit, offset int) ([]*domain.Document, error) {
	var docs []*domain.Document
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&docs).Error
	return docs, err
}