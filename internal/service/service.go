package service

import (
	"context"
	"esapp/internal/domain"
	"esapp/internal/elasticsearch"
	"esapp/internal/repository"
	"esapp/pkg/logger"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"
)

type DocumentService interface {
	CreateDocument(ctx context.Context, req *domain.DocumentRequest) (*domain.DocumentResponse, error)
	GetDocument(ctx context.Context, id string) (*domain.DocumentResponse, error)
	UpdateDocument(ctx context.Context, id string, req *domain.DocumentRequest) (*domain.DocumentResponse, error)
	DeleteDocument(ctx context.Context, id string) error
	UploadDocument(ctx context.Context, file multipart.File, header *multipart.FileHeader, req *domain.UploadRequest) (*domain.UploadResponse, error)
	ListDocuments(ctx context.Context, limit, offset int) ([]*domain.DocumentResponse, error)
}

type SearchService interface {
	BasicSearch(ctx context.Context, req *domain.SearchRequest) (*domain.SearchResponse, error)
	AdvancedSearch(ctx context.Context, req *domain.AdvancedSearchRequest) (*domain.SearchResponse, error)
	GetSuggestions(ctx context.Context, query string) ([]*domain.SearchSuggestion, error)
	FacetedSearch(ctx context.Context, req *domain.SearchRequest) (*domain.FacetResult, error)
}

type AnalyticsService interface {
	LogSearch(ctx context.Context, query string, userID string, resultsCount int, responseTime int64, filters map[string]interface{}) error
	GetPopularSearches(ctx context.Context, limit int) ([]*domain.PopularSearch, error)
	GetSearchTrends(ctx context.Context, days int) ([]*domain.SearchTrend, error)
	GetPerformanceStats(ctx context.Context) (*domain.PerformanceStats, error)
}

type Services struct {
	Document  DocumentService
	Search    SearchService
	Analytics AnalyticsService
}

func NewServices(repos *repository.Repositories, esClient *elasticsearch.Client) *Services {
	return &Services{
		Document:  NewDocumentService(repos.Document, repos.Search),
		Search:    NewSearchService(repos.Search, repos.Analytics),
		Analytics: NewAnalyticsService(repos.Analytics),
	}
}

// 文档服务实现
type documentService struct {
	repo       repository.DocumentRepository
	searchRepo repository.SearchRepository
}

func NewDocumentService(repo repository.DocumentRepository, searchRepo repository.SearchRepository) DocumentService {
	return &documentService{
		repo:       repo,
		searchRepo: searchRepo,
	}
}

func (s *documentService) CreateDocument(ctx context.Context, req *domain.DocumentRequest) (*domain.DocumentResponse, error) {
	doc := &domain.Document{
		Title:    req.Title,
		Content:  req.Content,
		Summary:  req.Summary,
		Author:   req.Author,
		Tags:     req.Tags,
		Category: req.Category,
	}

	// 保存到数据库
	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// 索引到Elasticsearch
	if err := s.searchRepo.IndexDocument(ctx, doc); err != nil {
		logger.WithField("doc_id", doc.ID).Error("Failed to index document:", err)
	}

	response := doc.ToResponse(true)
	return &response, nil
}

func (s *documentService) GetDocument(ctx context.Context, id string) (*domain.DocumentResponse, error) {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	response := doc.ToResponse(true)
	return &response, nil
}

func (s *documentService) UpdateDocument(ctx context.Context, id string, req *domain.DocumentRequest) (*domain.DocumentResponse, error) {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("document not found: %w", err)
	}

	// 更新字段
	doc.Title = req.Title
	doc.Content = req.Content
	doc.Summary = req.Summary
	doc.Author = req.Author
	doc.Tags = req.Tags
	doc.Category = req.Category

	// 保存到数据库
	if err := s.repo.Update(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	// 更新Elasticsearch索引
	if err := s.searchRepo.IndexDocument(ctx, doc); err != nil {
		logger.WithField("doc_id", doc.ID).Error("Failed to reindex document:", err)
	}

	response := doc.ToResponse(true)
	return &response, nil
}

func (s *documentService) DeleteDocument(ctx context.Context, id string) error {
	// 从数据库删除
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	// 从Elasticsearch删除
	if err := s.searchRepo.DeleteFromIndex(ctx, id); err != nil {
		logger.WithField("doc_id", id).Error("Failed to delete from search index:", err)
	}

	return nil
}

func (s *documentService) UploadDocument(ctx context.Context, file multipart.File, header *multipart.FileHeader, req *domain.UploadRequest) (*domain.UploadResponse, error) {
	// 读取文件内容
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 提取文本内容（简化处理，实际应该根据文件类型使用不同的解析器）
	textContent := s.extractTextContent(content, header.Filename)

	// 创建文档
	doc := &domain.Document{
		Title:    s.getTitle(req.Title, header.Filename),
		Content:  textContent,
		Summary:  s.generateSummary(textContent),
		Author:   req.Author,
		Tags:     req.Tags,
		Category: req.Category,
		FileType: s.getFileType(header.Filename),
		FileSize: header.Size,
		FilePath: s.saveFile(content, header.Filename), // 实际应该保存到文件系统
	}

	// 保存到数据库
	if err := s.repo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// 索引到Elasticsearch
	if err := s.searchRepo.IndexDocument(ctx, doc); err != nil {
		logger.WithField("doc_id", doc.ID).Error("Failed to index document:", err)
	}

	return &domain.UploadResponse{
		DocumentID: doc.ID,
		Message:    "Document uploaded and indexed successfully",
	}, nil
}

func (s *documentService) ListDocuments(ctx context.Context, limit, offset int) ([]*domain.DocumentResponse, error) {
	docs, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	responses := make([]*domain.DocumentResponse, len(docs))
	for i, doc := range docs {
		response := doc.ToResponse(false)
		responses[i] = &response
	}

	return responses, nil
}

func (s *documentService) extractTextContent(content []byte, filename string) string {
	// 简化处理，实际应该根据文件类型使用不同的解析器
	fileExt := strings.ToLower(filepath.Ext(filename))
	switch fileExt {
	case ".txt":
		return string(content)
	case ".md":
		return string(content)
	default:
		// 对于其他格式，这里应该使用相应的解析库
		return string(content)
	}
}

func (s *documentService) getTitle(title, filename string) string {
	if title != "" {
		return title
	}
	return strings.TrimSuffix(filename, filepath.Ext(filename))
}

func (s *documentService) generateSummary(content string) string {
	// 简化处理，取前200个字符作为摘要
	if len(content) > 200 {
		return content[:200] + "..."
	}
	return content
}

func (s *documentService) getFileType(filename string) string {
	return strings.ToLower(filepath.Ext(filename))
}

func (s *documentService) saveFile(content []byte, filename string) string {
	// 实际应该保存到文件系统或对象存储
	// 这里只是返回一个虚拟路径
	return fmt.Sprintf("/uploads/%s", filename)
}

// 搜索服务实现
type searchService struct {
	searchRepo    repository.SearchRepository
	analyticsRepo repository.AnalyticsRepository
}

func NewSearchService(searchRepo repository.SearchRepository, analyticsRepo repository.AnalyticsRepository) SearchService {
	return &searchService{
		searchRepo:    searchRepo,
		analyticsRepo: analyticsRepo,
	}
}

func (s *searchService) BasicSearch(ctx context.Context, req *domain.SearchRequest) (*domain.SearchResponse, error) {
	start := time.Now()
	
	result, err := s.searchRepo.SearchDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// 记录搜索日志（异步）
	go func() {
		responseTime := time.Since(start).Milliseconds()
		filters := make(map[string]interface{})
		if req.Category != "" {
			filters["category"] = req.Category
		}
		if req.Author != "" {
			filters["author"] = req.Author
		}
		if len(req.Tags) > 0 {
			filters["tags"] = req.Tags
		}

		logCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		s.analyticsRepo.LogSearch(logCtx, &domain.SearchLog{
			Query:        req.Query,
			UserID:       "anonymous", // 实际应该从上下文获取
			ResultsCount: int(result.Total),
			ResponseTime: responseTime,
			Filters:      filters,
		})
	}()

	return result, nil
}

func (s *searchService) AdvancedSearch(ctx context.Context, req *domain.AdvancedSearchRequest) (*domain.SearchResponse, error) {
	return s.searchRepo.AdvancedSearch(ctx, req)
}

func (s *searchService) GetSuggestions(ctx context.Context, query string) ([]*domain.SearchSuggestion, error) {
	return s.searchRepo.GetSuggestions(ctx, query)
}

func (s *searchService) FacetedSearch(ctx context.Context, req *domain.SearchRequest) (*domain.FacetResult, error) {
	return s.searchRepo.FacetedSearch(ctx, req)
}

// 分析服务实现
type analyticsService struct {
	repo repository.AnalyticsRepository
}

func NewAnalyticsService(repo repository.AnalyticsRepository) AnalyticsService {
	return &analyticsService{repo: repo}
}

func (s *analyticsService) LogSearch(ctx context.Context, query string, userID string, resultsCount int, responseTime int64, filters map[string]interface{}) error {
	log := &domain.SearchLog{
		Query:        query,
		UserID:       userID,
		ResultsCount: resultsCount,
		ResponseTime: responseTime,
		Filters:      filters,
		Timestamp:    time.Now(),
	}

	return s.repo.LogSearch(ctx, log)
}

func (s *analyticsService) GetPopularSearches(ctx context.Context, limit int) ([]*domain.PopularSearch, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	return s.repo.GetPopularSearches(ctx, limit)
}

func (s *analyticsService) GetSearchTrends(ctx context.Context, days int) ([]*domain.SearchTrend, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	return s.repo.GetSearchTrends(ctx, days)
}

func (s *analyticsService) GetPerformanceStats(ctx context.Context) (*domain.PerformanceStats, error) {
	return s.repo.GetPerformanceStats(ctx)
}