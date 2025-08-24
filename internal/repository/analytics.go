package repository

import (
	"context"
	"fmt"
	"time"

	"esapp/internal/domain"
	"esapp/internal/elasticsearch"
	"esapp/pkg/logger"

	"github.com/olivere/elastic/v7"
	"gorm.io/gorm"
)

const SearchLogsIndex = "search_logs"

type analyticsRepository struct {
	db       *gorm.DB
	esClient *elasticsearch.Client
}

func NewAnalyticsRepository(db *gorm.DB, esClient *elasticsearch.Client) AnalyticsRepository {
	repo := &analyticsRepository{
		db:       db,
		esClient: esClient,
	}

	// 自动迁移
	db.AutoMigrate(&domain.SearchLog{})

	// 初始化搜索日志索引
	if err := repo.initSearchLogsIndex(); err != nil {
		logger.Error("Failed to initialize search logs index:", err)
	}

	return repo
}

func (r *analyticsRepository) initSearchLogsIndex() error {
	ctx := context.Background()
	mapping := elasticsearch.GetSearchLogMapping()
	return r.esClient.CreateIndex(ctx, SearchLogsIndex, mapping)
}

func (r *analyticsRepository) LogSearch(ctx context.Context, log *domain.SearchLog) error {
	// 保存到数据库
	if err := r.db.WithContext(ctx).Create(log).Error; err != nil {
		logger.Error("Failed to save search log to database:", err)
	}

	// 保存到Elasticsearch用于分析
	esLog := map[string]interface{}{
		"query":         log.Query,
		"user_id":       log.UserID,
		"results_count": log.ResultsCount,
		"response_time": log.ResponseTime,
		"timestamp":     log.Timestamp,
		"filters":       log.Filters,
	}

	if err := r.esClient.IndexDocument(ctx, SearchLogsIndex, log.ID, esLog); err != nil {
		logger.WithField("log_id", log.ID).Error("Failed to index search log:", err)
		return fmt.Errorf("failed to index search log: %w", err)
	}

	return nil
}

func (r *analyticsRepository) GetPopularSearches(ctx context.Context, limit int) ([]*domain.PopularSearch, error) {
	// 使用Elasticsearch聚合查询获取热门搜索
	agg := elastic.NewTermsAggregation().
		Field("query.keyword").
		Size(limit).
		Order("_count", false)

	// 只统计最近30天的数据
	dateRange := elastic.NewRangeQuery("timestamp").
		Gte(time.Now().AddDate(0, 0, -30))

	result, err := r.esClient.GetClient().Search().
		Index(SearchLogsIndex).
		Query(dateRange).
		Size(0).
		Aggregation("popular_queries", agg).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to get popular searches: %w", err)
	}

	var popularSearches []*domain.PopularSearch
	if agg, found := result.Aggregations.Terms("popular_queries"); found {
		for _, bucket := range agg.Buckets {
			popularSearches = append(popularSearches, &domain.PopularSearch{
				Query: fmt.Sprintf("%v", bucket.Key),
				Count: bucket.DocCount,
			})
		}
	}

	return popularSearches, nil
}

func (r *analyticsRepository) GetSearchTrends(ctx context.Context, days int) ([]*domain.SearchTrend, error) {
	// 使用日期直方图聚合分析搜索趋势
	dateHistogram := elastic.NewDateHistogramAggregation().
		Field("timestamp").
		CalendarInterval("1d").
		MinDocCount(0)

	// 设置时间范围
	dateRange := elastic.NewRangeQuery("timestamp").
		Gte(time.Now().AddDate(0, 0, -days))

	result, err := r.esClient.GetClient().Search().
		Index(SearchLogsIndex).
		Query(dateRange).
		Size(0).
		Aggregation("search_trends", dateHistogram).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to get search trends: %w", err)
	}

	var trends []*domain.SearchTrend
	if agg, found := result.Aggregations.DateHistogram("search_trends"); found {
		for _, bucket := range agg.Buckets {
			timestamp := time.Unix(0, int64(bucket.Key)*int64(time.Millisecond))
			trends = append(trends, &domain.SearchTrend{
				Query:     "All Queries", // 这里是总体趋势，具体查询需要嵌套聚合
				Count:     bucket.DocCount,
				Timestamp: timestamp,
			})
		}
	}

	return trends, nil
}

func (r *analyticsRepository) GetPerformanceStats(ctx context.Context) (*domain.PerformanceStats, error) {
	// 使用聚合查询获取性能统计
	countAgg := elastic.NewValueCountAggregation().Field("query.keyword")
	avgResponseAgg := elastic.NewAvgAggregation().Field("response_time")
	slowQueriesAgg := elastic.NewFilterAggregation().
		Filter(elastic.NewRangeQuery("response_time").Gte(1000)) // 超过1秒的查询

	// 最近7天的数据
	dateRange := elastic.NewRangeQuery("timestamp").
		Gte(time.Now().AddDate(0, 0, -7))

	result, err := r.esClient.GetClient().Search().
		Index(SearchLogsIndex).
		Query(dateRange).
		Size(0).
		Aggregation("total_count", countAgg).
		Aggregation("avg_response", avgResponseAgg).
		Aggregation("slow_queries", slowQueriesAgg).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to get performance stats: %w", err)
	}

	stats := &domain.PerformanceStats{}

	// 解析聚合结果
	if agg, found := result.Aggregations.ValueCount("total_count"); found {
		if agg.Value != nil {
			stats.TotalSearches = int64(*agg.Value)
		}
	}

	if agg, found := result.Aggregations.Avg("avg_response"); found {
		if agg.Value != nil {
			stats.AverageResponse = *agg.Value
		}
	}

	if agg, found := result.Aggregations.Filter("slow_queries"); found {
		stats.SlowQueries = agg.DocCount
	}

	// 计算错误率（简化处理，这里假设没有错误）
	stats.ErrorRate = 0.0

	return stats, nil
}