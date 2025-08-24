package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"esapp/internal/config"
	"esapp/internal/handler"
	"esapp/internal/repository"
	"esapp/internal/service"
	"esapp/internal/elasticsearch"
	"esapp/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化日志
	logger.Init(cfg.LogLevel)

	// 初始化数据库
	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 初始化Elasticsearch
	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}

	// 初始化Redis
	redisClient, err := initRedis(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// 初始化仓储层
	repos := repository.NewRepositories(db, esClient, redisClient)

	// 初始化服务层
	services := service.NewServices(repos, esClient)

	// 初始化处理器
	handlers := handler.NewHandler(services)

	// 初始化Gin路由
	router := setupRouter(handlers)

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Listen: %s\n", err)
		}
	}()

	fmt.Printf("Server started on port %s\n", cfg.Server.Port)

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	fmt.Println("Server exited")
}

func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.Database.Host, cfg.Database.User, cfg.Database.Password, cfg.Database.Name, cfg.Database.Port)
	
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}

func initRedis(cfg *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.Ping(ctx).Result()
	return client, err
}

func setupRouter(h *handler.Handler) *gin.Engine {
	router := gin.Default()
	
	// 中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	
	// 根路径
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "ESApp - 企业级文档搜索与分析系统",
			"version": "1.0.0",
			"endpoints": gin.H{
				"docs":      "/api/v1/documents",
				"search":    "/api/v1/search",
				"analytics": "/api/v1/analytics",
				"health":    "/health",
			},
		})
	})
	
	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"timestamp": time.Now(),
		})
	})
	
	// API路由组
	v1 := router.Group("/api/v1")
	{
		// 文档管理
		documents := v1.Group("/documents")
		{
			documents.POST("", h.CreateDocument)
			documents.GET("/:id", h.GetDocument)
			documents.PUT("/:id", h.UpdateDocument)
			documents.DELETE("/:id", h.DeleteDocument)
			documents.POST("/upload", h.UploadDocument)
		}

		// 搜索功能
		search := v1.Group("/search")
		{
			search.GET("", h.BasicSearch)
			search.POST("/advanced", h.AdvancedSearch)
			search.GET("/suggestions", h.SearchSuggestions)
			search.GET("/facets", h.FacetedSearch)
		}

		// 分析统计
		analytics := v1.Group("/analytics")
		{
			analytics.GET("/popular", h.PopularSearches)
			analytics.GET("/trends", h.SearchTrends)
			analytics.GET("/performance", h.PerformanceStats)
		}
	}

	return router
}