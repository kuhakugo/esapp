package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"esapp/internal/domain"
	"esapp/internal/elasticsearch"
	"esapp/pkg/logger"

	"github.com/olivere/elastic/v7"
)

const DocumentsIndex = "documents"

type searchRepository struct {
	client *elasticsearch.Client
}

func NewSearchRepository(client *elasticsearch.Client) SearchRepository {
	repo := &searchRepository{client: client}
	
	// 初始化索引
	if err := repo.initIndex(); err != nil {
		logger.Error("Failed to initialize search index:", err)
	}
	
	return repo
}

func (r *searchRepository) initIndex() error {
	ctx := context.Background()
	mapping := elasticsearch.GetDocumentMapping()
	return r.client.CreateIndex(ctx, DocumentsIndex, mapping)
}

func (r *searchRepository) IndexDocument(ctx context.Context, doc *domain.Document) error {
	esDoc := map[string]interface{}{
		"title":      doc.Title,
		"content":    doc.Content,
		"summary":    doc.Summary,
		"author":     doc.Author,
		"tags":       doc.Tags,
		"category":   doc.Category,
		"file_type":  doc.FileType,
		"file_size":  doc.FileSize,
		"file_path":  doc.FilePath,
		"created_at": doc.CreatedAt,
		"updated_at": doc.UpdatedAt,
	}

	return r.client.IndexDocument(ctx, DocumentsIndex, doc.ID, esDoc)
}

func (r *searchRepository) SearchDocuments(ctx context.Context, req *domain.SearchRequest) (*domain.SearchResponse, error) {
	// 构建查询
	query := r.buildQuery(req)
	
	// 设置分页
	size := req.Size
	if size <= 0 || size > 100 {
		size = 10
	}
	from := req.From
	if from < 0 {
		from = 0
	}

	// 执行搜索
	searchService := r.client.GetClient().Search().
		Index(DocumentsIndex).
		Query(query).
		From(from).
		Size(size)

	// 添加排序
	if len(req.Sort) > 0 {
		for _, sort := range req.Sort {
			ascending := sort.Order != "desc"
			searchService = searchService.Sort(sort.Field, ascending)
		}
	} else {
		// 默认按相关性排序
		searchService = searchService.Sort("_score", false)
	}

	// 添加高亮
	if req.Highlight {
		highlight := elastic.NewHighlight().
			Field("title").
			Field("content").
			Field("summary").
			PreTags("<mark>").
			PostTags("</mark>")
		searchService = searchService.Highlight(highlight)
	}

	start := time.Now()
	result, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	took := time.Since(start).Milliseconds()

	// 解析结果
	documents := make([]domain.DocumentResponse, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		var doc domain.DocumentResponse
		if err := json.Unmarshal(hit.Source, &doc); err != nil {
			logger.WithField("doc_id", hit.Id).Error("Failed to unmarshal document")
			continue
		}
		doc.ID = hit.Id
		documents = append(documents, doc)
	}

	return &domain.SearchResponse{
		Total:     result.Hits.TotalHits.Value,
		Documents: documents,
		Took:      took,
		MaxScore:  result.Hits.MaxScore,
	}, nil
}

func (r *searchRepository) AdvancedSearch(ctx context.Context, req *domain.AdvancedSearchRequest) (*domain.SearchResponse, error) {
	boolQuery := elastic.NewBoolQuery()

	// 构建must查询
	for _, clause := range req.Must {
		query := r.buildQueryClause(clause)
		if query != nil {
			boolQuery = boolQuery.Must(query)
		}
	}

	// 构建should查询
	for _, clause := range req.Should {
		query := r.buildQueryClause(clause)
		if query != nil {
			boolQuery = boolQuery.Should(query)
		}
	}

	// 构建must_not查询
	for _, clause := range req.MustNot {
		query := r.buildQueryClause(clause)
		if query != nil {
			boolQuery = boolQuery.MustNot(query)
		}
	}

	// 构建filter查询
	for _, clause := range req.Filter {
		query := r.buildQueryClause(clause)
		if query != nil {
			boolQuery = boolQuery.Filter(query)
		}
	}

	// 设置分页
	size := req.Size
	if size <= 0 || size > 100 {
		size = 10
	}
	from := req.From
	if from < 0 {
		from = 0
	}

	searchService := r.client.GetClient().Search().
		Index(DocumentsIndex).
		Query(boolQuery).
		From(from).
		Size(size)

	// 添加排序
	if len(req.Sort) > 0 {
		for _, sort := range req.Sort {
			ascending := sort.Order != "desc"
			searchService = searchService.Sort(sort.Field, ascending)
		}
	}

	// 添加聚合
	if len(req.Aggs) > 0 {
		for name, agg := range req.Aggs {
			// 这里可以根据agg的配置构建相应的聚合
			// 简化处理，只添加terms聚合
			if field, ok := agg.(string); ok {
				searchService = searchService.Aggregation(name, elastic.NewTermsAggregation().Field(field))
			}
		}
	}

	start := time.Now()
	result, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("advanced search failed: %w", err)
	}
	took := time.Since(start).Milliseconds()

	// 解析结果
	documents := make([]domain.DocumentResponse, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		var doc domain.DocumentResponse
		if err := json.Unmarshal(hit.Source, &doc); err != nil {
			logger.WithField("doc_id", hit.Id).Error("Failed to unmarshal document")
			continue
		}
		doc.ID = hit.Id
		documents = append(documents, doc)
	}

	// 解析聚合结果
	facets := make(map[string]interface{})
	if result.Aggregations != nil {
		for name := range result.Aggregations {
			if terms, found := result.Aggregations.Terms(name); found {
				buckets := make([]domain.FacetBucket, 0, len(terms.Buckets))
				for _, bucket := range terms.Buckets {
					buckets = append(buckets, domain.FacetBucket{
						Key:      fmt.Sprintf("%v", bucket.Key),
						DocCount: bucket.DocCount,
					})
				}
				facets[name] = buckets
			}
		}
	}

	return &domain.SearchResponse{
		Total:     result.Hits.TotalHits.Value,
		Documents: documents,
		Took:      took,
		MaxScore:  result.Hits.MaxScore,
		Facets:    facets,
	}, nil
}

func (r *searchRepository) GetSuggestions(ctx context.Context, query string) ([]*domain.SearchSuggestion, error) {
	suggester := elastic.NewCompletionSuggester("suggestions").
		Text(query).
		Field("title.suggest")

	result, err := r.client.GetClient().Search().
		Index(DocumentsIndex).
		Size(0).
		Suggester(suggester).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("suggestion search failed: %w", err)
	}

	suggestions := make([]*domain.SearchSuggestion, 0)
	if result.Suggest != nil {
		if suggest, found := result.Suggest["suggestions"]; found {
			for _, suggestion := range suggest {
				options := make([]domain.SuggestionOption, 0, len(suggestion.Options))
				for _, option := range suggestion.Options {
					options = append(options, domain.SuggestionOption{
						Text:  option.Text,
						Score: option.Score,
					})
				}
				suggestions = append(suggestions, &domain.SearchSuggestion{
					Text:    suggestion.Text,
					Score:   0, // completion suggester doesn't provide score at this level
					Options: options,
				})
			}
		}
	}

	return suggestions, nil
}

func (r *searchRepository) FacetedSearch(ctx context.Context, req *domain.SearchRequest) (*domain.FacetResult, error) {
	query := r.buildQuery(req)

	// 构建聚合
	categoryAgg := elastic.NewTermsAggregation().Field("category").Size(10)
	authorAgg := elastic.NewTermsAggregation().Field("author").Size(10)
	fileTypeAgg := elastic.NewTermsAggregation().Field("file_type").Size(10)
	tagsAgg := elastic.NewTermsAggregation().Field("tags").Size(20)

	result, err := r.client.GetClient().Search().
		Index(DocumentsIndex).
		Query(query).
		Size(0).
		Aggregation("categories", categoryAgg).
		Aggregation("authors", authorAgg).
		Aggregation("file_types", fileTypeAgg).
		Aggregation("tags", tagsAgg).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("faceted search failed: %w", err)
	}

	facetResult := &domain.FacetResult{}

	// 解析聚合结果
	if agg, found := result.Aggregations.Terms("categories"); found {
		for _, bucket := range agg.Buckets {
			facetResult.Categories = append(facetResult.Categories, domain.FacetBucket{
				Key:      fmt.Sprintf("%v", bucket.Key),
				DocCount: bucket.DocCount,
			})
		}
	}

	if agg, found := result.Aggregations.Terms("authors"); found {
		for _, bucket := range agg.Buckets {
			facetResult.Authors = append(facetResult.Authors, domain.FacetBucket{
				Key:      fmt.Sprintf("%v", bucket.Key),
				DocCount: bucket.DocCount,
			})
		}
	}

	if agg, found := result.Aggregations.Terms("file_types"); found {
		for _, bucket := range agg.Buckets {
			facetResult.FileTypes = append(facetResult.FileTypes, domain.FacetBucket{
				Key:      fmt.Sprintf("%v", bucket.Key),
				DocCount: bucket.DocCount,
			})
		}
	}

	if agg, found := result.Aggregations.Terms("tags"); found {
		for _, bucket := range agg.Buckets {
			facetResult.Tags = append(facetResult.Tags, domain.FacetBucket{
				Key:      fmt.Sprintf("%v", bucket.Key),
				DocCount: bucket.DocCount,
			})
		}
	}

	return facetResult, nil
}

func (r *searchRepository) DeleteFromIndex(ctx context.Context, documentID string) error {
	return r.client.DeleteDocument(ctx, DocumentsIndex, documentID)
}

func (r *searchRepository) buildQuery(req *domain.SearchRequest) elastic.Query {
	boolQuery := elastic.NewBoolQuery()

	// 主查询
	if req.Query != "" {
		multiMatch := elastic.NewMultiMatchQuery(req.Query, "title^3", "content", "summary^2").
			Type("best_fields").
			Fuzziness("AUTO")
		boolQuery = boolQuery.Must(multiMatch)
	} else {
		boolQuery = boolQuery.Must(elastic.NewMatchAllQuery())
	}

	// 过滤条件
	if req.Category != "" {
		boolQuery = boolQuery.Filter(elastic.NewTermQuery("category", req.Category))
	}

	if req.Author != "" {
		boolQuery = boolQuery.Filter(elastic.NewTermQuery("author", req.Author))
	}

	if req.FileType != "" {
		boolQuery = boolQuery.Filter(elastic.NewTermQuery("file_type", req.FileType))
	}

	if len(req.Tags) > 0 {
		tagQueries := make([]elastic.Query, len(req.Tags))
		for i, tag := range req.Tags {
			tagQueries[i] = elastic.NewTermQuery("tags", tag)
		}
		boolQuery = boolQuery.Filter(elastic.NewBoolQuery().Should(tagQueries...))
	}

	// 日期范围
	if req.DateFrom != nil || req.DateTo != nil {
		rangeQuery := elastic.NewRangeQuery("created_at")
		if req.DateFrom != nil {
			rangeQuery = rangeQuery.Gte(*req.DateFrom)
		}
		if req.DateTo != nil {
			rangeQuery = rangeQuery.Lte(*req.DateTo)
		}
		boolQuery = boolQuery.Filter(rangeQuery)
	}

	return boolQuery
}

func (r *searchRepository) buildQueryClause(clause domain.QueryClause) elastic.Query {
	switch clause.Type {
	case "match":
		return elastic.NewMatchQuery(clause.Field, clause.Value)
	case "term":
		return elastic.NewTermQuery(clause.Field, clause.Value)
	case "range":
		if rangeParams, ok := clause.Value.(map[string]interface{}); ok {
			rangeQuery := elastic.NewRangeQuery(clause.Field)
			if gte, exists := rangeParams["gte"]; exists {
				rangeQuery = rangeQuery.Gte(gte)
			}
			if lte, exists := rangeParams["lte"]; exists {
				rangeQuery = rangeQuery.Lte(lte)
			}
			if gt, exists := rangeParams["gt"]; exists {
				rangeQuery = rangeQuery.Gt(gt)
			}
			if lt, exists := rangeParams["lt"]; exists {
				rangeQuery = rangeQuery.Lt(lt)
			}
			return rangeQuery
		}
	case "wildcard":
		return elastic.NewWildcardQuery(clause.Field, fmt.Sprintf("%v", clause.Value))
	case "fuzzy":
		fuzzyQuery := elastic.NewFuzzyQuery(clause.Field, clause.Value)
		if clause.Params != nil {
			if fuzziness, ok := clause.Params["fuzziness"]; ok {
				fuzzyQuery = fuzzyQuery.Fuzziness(fmt.Sprintf("%v", fuzziness))
			}
		}
		return fuzzyQuery
	}
	return nil
}