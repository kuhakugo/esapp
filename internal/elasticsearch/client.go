package elasticsearch

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"esapp/internal/config"
	"esapp/pkg/logger"

	"github.com/olivere/elastic/v7"
)

type Client struct {
	client *elastic.Client
}

type IndexMapping struct {
	Mappings map[string]interface{} `json:"mappings"`
	Settings map[string]interface{} `json:"settings"`
}

func NewClient(cfg *config.Config) (*Client, error) {
	var options []elastic.ClientOptionFunc
	
	for _, url := range cfg.Elasticsearch.URLs {
		options = append(options, elastic.SetURL(url))
	}

	if cfg.Elasticsearch.Username != "" {
		options = append(options, elastic.SetBasicAuth(cfg.Elasticsearch.Username, cfg.Elasticsearch.Password))
	}

	options = append(options,
		elastic.SetSniff(false),
		elastic.SetHealthcheck(false),
		elastic.SetRetrier(elastic.NewBackoffRetrier(elastic.NewExponentialBackoff(100*time.Millisecond, 30*time.Second))),
	)

	client, err := elastic.NewClient(options...)
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	info, code, err := client.Ping(cfg.Elasticsearch.URLs[0]).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to ping Elasticsearch: %w", err)
	}

	logger.WithFields(map[string]interface{}{
		"cluster_name":    info.ClusterName,
		"version":         info.Version.Number,
		"status_code":     code,
	}).Info("Connected to Elasticsearch")

	return &Client{client: client}, nil
}

func (c *Client) GetClient() *elastic.Client {
	return c.client
}

func (c *Client) CreateIndex(ctx context.Context, indexName string, mapping IndexMapping) error {
	exists, err := c.client.IndexExists(indexName).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to check if index exists: %w", err)
	}

	if exists {
		logger.WithField("index", indexName).Info("Index already exists")
		return nil
	}

	mappingJSON, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("failed to marshal mapping: %w", err)
	}

	_, err = c.client.CreateIndex(indexName).BodyString(string(mappingJSON)).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to create index %s: %w", indexName, err)
	}

	logger.WithField("index", indexName).Info("Index created successfully")
	return nil
}

func (c *Client) DeleteIndex(ctx context.Context, indexName string) error {
	exists, err := c.client.IndexExists(indexName).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to check if index exists: %w", err)
	}

	if !exists {
		return fmt.Errorf("index %s does not exist", indexName)
	}

	_, err = c.client.DeleteIndex(indexName).Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete index %s: %w", indexName, err)
	}

	logger.WithField("index", indexName).Info("Index deleted successfully")
	return nil
}

func (c *Client) IndexDocument(ctx context.Context, indexName, documentID string, document interface{}) error {
	_, err := c.client.Index().
		Index(indexName).
		Id(documentID).
		BodyJson(document).
		Refresh("wait_for").
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to index document: %w", err)
	}

	return nil
}

func (c *Client) GetDocument(ctx context.Context, indexName, documentID string) (*elastic.GetResult, error) {
	result, err := c.client.Get().
		Index(indexName).
		Id(documentID).
		Do(ctx)

	if err != nil {
		if elastic.IsNotFound(err) {
			return nil, fmt.Errorf("document not found")
		}
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return result, nil
}

func (c *Client) UpdateDocument(ctx context.Context, indexName, documentID string, document interface{}) error {
	_, err := c.client.Update().
		Index(indexName).
		Id(documentID).
		Doc(document).
		Refresh("wait_for").
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	return nil
}

func (c *Client) DeleteDocument(ctx context.Context, indexName, documentID string) error {
	_, err := c.client.Delete().
		Index(indexName).
		Id(documentID).
		Refresh("wait_for").
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	return nil
}

func (c *Client) Search(ctx context.Context, indexName string, query elastic.Query, from, size int) (*elastic.SearchResult, error) {
	searchService := c.client.Search().
		Index(indexName).
		Query(query).
		From(from).
		Size(size)

	result, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}

	return result, nil
}

func (c *Client) BulkIndex(ctx context.Context, indexName string, documents []BulkDocument) error {
	bulk := c.client.Bulk()

	for _, doc := range documents {
		req := elastic.NewBulkIndexRequest().
			Index(indexName).
			Id(doc.ID).
			Doc(doc.Document)
		bulk = bulk.Add(req)
	}

	response, err := bulk.Refresh("wait_for").Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to execute bulk index: %w", err)
	}

	if response.Errors {
		logger.WithField("errors", len(response.Failed())).Warn("Some documents failed to index")
		for _, item := range response.Failed() {
			logger.WithFields(map[string]interface{}{
				"id":     item.Id,
				"error":  item.Error,
				"status": item.Status,
			}).Error("Failed to index document")
		}
	}

	logger.WithFields(map[string]interface{}{
		"indexed": len(response.Indexed()),
		"failed":  len(response.Failed()),
	}).Info("Bulk index completed")

	return nil
}

func (c *Client) Aggregate(ctx context.Context, indexName string, query elastic.Query, agg elastic.Aggregation, aggName string) (*elastic.SearchResult, error) {
	searchService := c.client.Search().
		Index(indexName).
		Query(query).
		Size(0).
		Aggregation(aggName, agg)

	result, err := searchService.Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute aggregation: %w", err)
	}

	return result, nil
}

func (c *Client) ClusterHealth(ctx context.Context) (*elastic.ClusterHealthResponse, error) {
	health, err := c.client.ClusterHealth().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster health: %w", err)
	}

	return health, nil
}

type BulkDocument struct {
	ID       string      `json:"id"`
	Document interface{} `json:"document"`
}

// 索引映射配置
func GetDocumentMapping() IndexMapping {
	return IndexMapping{
		Settings: map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 1,
			"analysis": map[string]interface{}{
				"analyzer": map[string]interface{}{
					"ik_max_word": map[string]interface{}{
						"type":      "custom",
						"tokenizer": "ik_max_word",
					},
					"ik_smart": map[string]interface{}{
						"type":      "custom", 
						"tokenizer": "ik_smart",
					},
				},
			},
		},
		Mappings: map[string]interface{}{
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":     "text",
					"analyzer": "ik_max_word",
					"search_analyzer": "ik_smart",
					"fields": map[string]interface{}{
						"keyword": map[string]interface{}{
							"type": "keyword",
						},
					},
				},
				"content": map[string]interface{}{
					"type":     "text",
					"analyzer": "ik_max_word",
					"search_analyzer": "ik_smart",
				},
				"summary": map[string]interface{}{
					"type":     "text",
					"analyzer": "ik_max_word",
					"search_analyzer": "ik_smart",
				},
				"author": map[string]interface{}{
					"type": "keyword",
				},
				"tags": map[string]interface{}{
					"type": "keyword",
				},
				"category": map[string]interface{}{
					"type": "keyword",
				},
				"file_type": map[string]interface{}{
					"type": "keyword",
				},
				"file_size": map[string]interface{}{
					"type": "long",
				},
				"file_path": map[string]interface{}{
					"type": "keyword",
				},
				"created_at": map[string]interface{}{
					"type": "date",
				},
				"updated_at": map[string]interface{}{
					"type": "date",
				},
			},
		},
	}
}

func GetSearchLogMapping() IndexMapping {
	return IndexMapping{
		Settings: map[string]interface{}{
			"number_of_shards":   1,
			"number_of_replicas": 0,
		},
		Mappings: map[string]interface{}{
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type": "text",
				},
				"user_id": map[string]interface{}{
					"type": "keyword",
				},
				"results_count": map[string]interface{}{
					"type": "integer",
				},
				"response_time": map[string]interface{}{
					"type": "long",
				},
				"timestamp": map[string]interface{}{
					"type": "date",
				},
				"filters": map[string]interface{}{
					"type": "object",
				},
			},
		},
	}
}