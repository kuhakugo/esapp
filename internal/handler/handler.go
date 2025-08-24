package handler

import (
	"net/http"
	"strconv"

	"esapp/internal/domain"
	"esapp/internal/service"
	"esapp/pkg/logger"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	services *service.Services
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewHandler(services *service.Services) *Handler {
	return &Handler{services: services}
}

// 文档管理处理器

// @Summary 创建文档
// @Description 创建新文档
// @Tags documents
// @Accept json
// @Produce json
// @Param document body domain.DocumentRequest true "Document data"
// @Success 201 {object} Response{data=domain.DocumentResponse}
// @Failure 400 {object} Response
// @Router /api/v1/documents [post]
func (h *Handler) CreateDocument(c *gin.Context) {
	var req domain.DocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request data",
		})
		return
	}

	doc, err := h.services.Document.CreateDocument(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Failed to create document:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create document",
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "Document created successfully",
		Data:    doc,
	})
}

// @Summary 获取文档
// @Description 根据ID获取文档详情
// @Tags documents
// @Produce json
// @Param id path string true "Document ID"
// @Success 200 {object} Response{data=domain.DocumentResponse}
// @Failure 404 {object} Response
// @Router /api/v1/documents/{id} [get]
func (h *Handler) GetDocument(c *gin.Context) {
	id := c.Param("id")
	
	doc, err := h.services.Document.GetDocument(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "Document not found",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    doc,
	})
}

// @Summary 更新文档
// @Description 更新文档信息
// @Tags documents
// @Accept json
// @Produce json
// @Param id path string true "Document ID"
// @Param document body domain.DocumentRequest true "Document data"
// @Success 200 {object} Response{data=domain.DocumentResponse}
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/documents/{id} [put]
func (h *Handler) UpdateDocument(c *gin.Context) {
	id := c.Param("id")
	
	var req domain.DocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request data",
		})
		return
	}

	doc, err := h.services.Document.UpdateDocument(c.Request.Context(), id, &req)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "Document not found",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Document updated successfully",
		Data:    doc,
	})
}

// @Summary 删除文档
// @Description 删除文档
// @Tags documents
// @Param id path string true "Document ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/documents/{id} [delete]
func (h *Handler) DeleteDocument(c *gin.Context) {
	id := c.Param("id")
	
	err := h.services.Document.DeleteDocument(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "Document not found",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Document deleted successfully",
	})
}

// @Summary 上传文档
// @Description 上传文档文件并建立索引
// @Tags documents
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Document file"
// @Param title formData string false "Document title"
// @Param author formData string false "Document author"
// @Param category formData string false "Document category"
// @Success 201 {object} Response{data=domain.UploadResponse}
// @Failure 400 {object} Response
// @Router /api/v1/documents/upload [post]
func (h *Handler) UploadDocument(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "No file uploaded",
		})
		return
	}
	defer file.Close()

	req := &domain.UploadRequest{
		Title:    c.PostForm("title"),
		Author:   c.PostForm("author"),
		Category: c.PostForm("category"),
		Tags:     []string{}, // 可以从form解析tags
	}

	result, err := h.services.Document.UploadDocument(c.Request.Context(), file, header, req)
	if err != nil {
		logger.Error("Failed to upload document:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to upload document",
		})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "Document uploaded successfully",
		Data:    result,
	})
}

// 搜索处理器

// @Summary 基础搜索
// @Description 执行基础文档搜索
// @Tags search
// @Produce json
// @Param query query string true "Search query"
// @Param category query string false "Filter by category"
// @Param author query string false "Filter by author"
// @Param file_type query string false "Filter by file type"
// @Param size query int false "Page size (default 10)"
// @Param from query int false "Offset (default 0)"
// @Param highlight query bool false "Enable highlighting"
// @Success 200 {object} Response{data=domain.SearchResponse}
// @Failure 400 {object} Response
// @Router /api/v1/search [get]
func (h *Handler) BasicSearch(c *gin.Context) {
	var req domain.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid query parameters",
		})
		return
	}

	result, err := h.services.Search.BasicSearch(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Search failed:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Search failed",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Search completed successfully",
		Data:    result,
	})
}

// @Summary 高级搜索
// @Description 执行高级文档搜索
// @Tags search
// @Accept json
// @Produce json
// @Param search body domain.AdvancedSearchRequest true "Advanced search parameters"
// @Success 200 {object} Response{data=domain.SearchResponse}
// @Failure 400 {object} Response
// @Router /api/v1/search/advanced [post]
func (h *Handler) AdvancedSearch(c *gin.Context) {
	var req domain.AdvancedSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request data",
		})
		return
	}

	result, err := h.services.Search.AdvancedSearch(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Advanced search failed:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Advanced search failed",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Advanced search completed successfully",
		Data:    result,
	})
}

// @Summary 搜索建议
// @Description 获取搜索建议
// @Tags search
// @Produce json
// @Param q query string true "Query prefix"
// @Success 200 {object} Response{data=[]domain.SearchSuggestion}
// @Failure 400 {object} Response
// @Router /api/v1/search/suggestions [get]
func (h *Handler) SearchSuggestions(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Query parameter 'q' is required",
		})
		return
	}

	suggestions, err := h.services.Search.GetSuggestions(c.Request.Context(), query)
	if err != nil {
		logger.Error("Failed to get suggestions:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get suggestions",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Suggestions retrieved successfully",
		Data:    suggestions,
	})
}

// @Summary 分面搜索
// @Description 执行分面搜索，返回搜索结果的分类统计
// @Tags search
// @Produce json
// @Param query query string false "Search query"
// @Param category query string false "Filter by category"
// @Param author query string false "Filter by author"
// @Success 200 {object} Response{data=domain.FacetResult}
// @Failure 400 {object} Response
// @Router /api/v1/search/facets [get]
func (h *Handler) FacetedSearch(c *gin.Context) {
	var req domain.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid query parameters",
		})
		return
	}

	result, err := h.services.Search.FacetedSearch(c.Request.Context(), &req)
	if err != nil {
		logger.Error("Faceted search failed:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Faceted search failed",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Faceted search completed successfully",
		Data:    result,
	})
}

// 分析统计处理器

// @Summary 热门搜索
// @Description 获取热门搜索词
// @Tags analytics
// @Produce json
// @Param limit query int false "Limit (default 10)"
// @Success 200 {object} Response{data=[]domain.PopularSearch}
// @Router /api/v1/analytics/popular [get]
func (h *Handler) PopularSearches(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	popular, err := h.services.Analytics.GetPopularSearches(c.Request.Context(), limit)
	if err != nil {
		logger.Error("Failed to get popular searches:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get popular searches",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Popular searches retrieved successfully",
		Data:    popular,
	})
}

// @Summary 搜索趋势
// @Description 获取搜索趋势数据
// @Tags analytics
// @Produce json
// @Param days query int false "Days (default 30)"
// @Success 200 {object} Response{data=[]domain.SearchTrend}
// @Router /api/v1/analytics/trends [get]
func (h *Handler) SearchTrends(c *gin.Context) {
	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil {
		days = 30
	}

	trends, err := h.services.Analytics.GetSearchTrends(c.Request.Context(), days)
	if err != nil {
		logger.Error("Failed to get search trends:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get search trends",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Search trends retrieved successfully",
		Data:    trends,
	})
}

// @Summary 性能统计
// @Description 获取搜索性能统计
// @Tags analytics
// @Produce json
// @Success 200 {object} Response{data=domain.PerformanceStats}
// @Router /api/v1/analytics/performance [get]
func (h *Handler) PerformanceStats(c *gin.Context) {
	stats, err := h.services.Analytics.GetPerformanceStats(c.Request.Context())
	if err != nil {
		logger.Error("Failed to get performance stats:", err)
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get performance stats",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Performance stats retrieved successfully",
		Data:    stats,
	})
}