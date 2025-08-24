# ESApp - 企业级文档搜索与分析系统

ESApp 是一个基于 Go 语言和 Elasticsearch 构建的企业级文档搜索与分析系统，提供高性能的全文搜索、智能分析和实时监控功能。

## ✨ 核心特性

### 🔍 强大的搜索功能
- **全文搜索**：支持多字段搜索，智能相关性排序
- **模糊搜索**：拼写错误容忍，自动纠错建议
- **高级搜索**：Boolean 查询，范围过滤，通配符匹配
- **分面搜索**：按类别、作者、文件类型等维度筛选
- **实时搜索建议**：输入时自动补全和建议

### 📄 文档管理
- **多格式支持**：PDF、Word、TXT、Markdown 等
- **批量上传**：支持文件批量处理和索引
- **元数据管理**：标题、作者、标签、分类等
- **版本控制**：文档更新历史追踪

### 📊 智能分析
- **搜索分析**：热门搜索词统计
- **趋势分析**：搜索趋势和用户行为分析  
- **性能监控**：响应时间、成功率等指标
- **可视化报表**：图表展示数据洞察

### 🏗️ 技术架构
- **微服务架构**：清晰的分层设计，易于扩展
- **高可用性**：Elasticsearch 集群，Redis 缓存
- **容器化部署**：Docker Compose 一键部署
- **监控体系**：Prometheus + Grafana 完整监控

## 📦 技术栈

### 后端核心
- **Go 1.21+** - 高性能 Web 服务
- **Gin** - 轻量级 Web 框架
- **Elasticsearch 8.x** - 分布式搜索引擎
- **PostgreSQL** - 关系数据库
- **Redis** - 内存缓存

### 基础设施
- **Docker** - 容器化部署
- **Prometheus** - 监控系统
- **Grafana** - 可视化面板
- **Kibana** - Elasticsearch 管理界面

## 🚀 快速开始

### 环境要求
- Docker 20.10+
- Docker Compose 2.0+
- Go 1.21+ (开发环境)
- 内存：至少 4GB
- 磁盘：至少 10GB

### 一键部署

```bash
# 克隆项目
git clone <repository-url>
cd esapp

# 启动所有服务
chmod +x scripts/start.sh
./scripts/start.sh
```

### 手动部署

```bash
# 1. 启动基础服务
docker-compose up -d postgres redis elasticsearch

# 2. 等待服务就绪
sleep 30

# 3. 启动应用
docker-compose up -d app

# 4. 查看状态
docker-compose ps
```

### 开发环境

```bash
# 1. 安装依赖
go mod download

# 2. 启动基础服务
docker-compose up -d postgres redis elasticsearch

# 3. 复制配置文件
cp config.local.yaml config.yaml

# 4. 运行应用
go run cmd/server/main.go
```

## 📋 API 文档

### 服务地址
- **应用服务**: http://localhost:8080
- **Elasticsearch**: http://localhost:9200  
- **Kibana**: http://localhost:5601
- **Grafana**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090

### 核心 API

#### 文档管理
```http
# 创建文档
POST /api/v1/documents
Content-Type: application/json

{
  "title": "示例文档",
  "content": "文档内容...",
  "author": "作者",
  "tags": ["标签1", "标签2"],
  "category": "分类"
}

# 上传文件
POST /api/v1/documents/upload
Content-Type: multipart/form-data

file: [文件]
title: "文档标题"
author: "作者"
category: "分类"

# 获取文档
GET /api/v1/documents/{id}

# 更新文档
PUT /api/v1/documents/{id}

# 删除文档
DELETE /api/v1/documents/{id}
```

#### 搜索功能
```http
# 基础搜索
GET /api/v1/search?query=关键词&category=分类&size=10&from=0

# 高级搜索
POST /api/v1/search/advanced
Content-Type: application/json

{
  "must": [
    {"type": "match", "field": "title", "value": "关键词"}
  ],
  "filter": [
    {"type": "term", "field": "category", "value": "技术"}
  ],
  "size": 10,
  "from": 0
}

# 搜索建议
GET /api/v1/search/suggestions?q=关键

# 分面搜索
GET /api/v1/search/facets?query=关键词
```

#### 分析统计
```http
# 热门搜索
GET /api/v1/analytics/popular?limit=10

# 搜索趋势
GET /api/v1/analytics/trends?days=30

# 性能统计
GET /api/v1/analytics/performance
```

## 🔧 配置说明

### 应用配置 (config.yaml)
```yaml
server:
  port: "8080"

database:
  host: "postgres"
  port: "5432"
  user: "postgres"
  password: "password"
  name: "esapp"

elasticsearch:
  urls:
    - "http://elasticsearch:9200"
  username: ""
  password: ""

redis:
  addr: "redis:6379"
  password: ""
  db: 0

log_level: "info"
```

### 环境变量
```bash
# 服务端口
SERVER_PORT=8080

# 数据库配置
DATABASE_HOST=postgres
DATABASE_USER=postgres
DATABASE_PASSWORD=password

# Elasticsearch 配置
ELASTICSEARCH_URLS=http://elasticsearch:9200

# Redis 配置
REDIS_ADDR=redis:6379

# 日志级别
LOG_LEVEL=info
```

## 📈 性能优化

### Elasticsearch 优化
- **分片策略**：根据数据量合理设置分片数
- **映射优化**：使用合适的字段类型和分析器
- **查询优化**：利用过滤器缓存，避免深度分页
- **索引优化**：定期合并段，清理无用索引

### 应用优化
- **连接池**：数据库和 Redis 连接池配置
- **缓存策略**：热点数据缓存，减少数据库压力
- **异步处理**：搜索日志异步写入
- **批量操作**：文档批量索引，提高吞吐量

## 🔍 深度 Elasticsearch 应用

### 1. 索引设计
```go
// 文档映射配置
mapping := map[string]interface{}{
    "mappings": map[string]interface{}{
        "properties": map[string]interface{}{
            "title": map[string]interface{}{
                "type": "text",
                "analyzer": "ik_max_word",
                "search_analyzer": "ik_smart",
            },
            "content": map[string]interface{}{
                "type": "text", 
                "analyzer": "ik_max_word",
            },
        },
    },
}
```

### 2. 高级查询
```go
// Boolean 查询组合
boolQuery := elastic.NewBoolQuery().
    Must(elastic.NewMultiMatchQuery("搜索词", "title^3", "content")).
    Filter(elastic.NewTermQuery("category", "技术")).
    Should(elastic.NewTermQuery("tags", "Go语言"))
```

### 3. 聚合分析
```go
// 分类统计聚合
categoryAgg := elastic.NewTermsAggregation().
    Field("category").
    Size(10).
    Order("_count", false)

// 日期直方图聚合
dateAgg := elastic.NewDateHistogramAggregation().
    Field("created_at").
    CalendarInterval("1d")
```

### 4. 搜索模板
```json
{
  "script": {
    "lang": "mustache",
    "source": {
      "query": {
        "bool": {
          "must": [
            {"match": {"title": "{{query_string}}"}}
          ],
          "filter": [
            {"term": {"category": "{{category}}"}}
          ]
        }
      }
    }
  }
}
```

## 🛠️ 开发指南

### 项目结构
```
esapp/
├── cmd/server/           # 应用入口
├── internal/            # 内部包
│   ├── config/         # 配置管理
│   ├── domain/         # 领域模型
│   ├── handler/        # HTTP 处理器
│   ├── service/        # 业务逻辑层
│   ├── repository/     # 数据访问层
│   └── elasticsearch/ # ES 专用操作
├── pkg/                # 公共包
│   ├── logger/        # 日志
│   ├── utils/         # 工具函数
│   └── validator/     # 验证器
├── scripts/           # 部署脚本
├── monitoring/        # 监控配置
└── docker-compose.yml # 容器编排
```

### 代码规范
```bash
# 代码检查
golangci-lint run

# 测试覆盖率
go test -race -coverprofile=coverage.out ./...

# 安全扫描
gosec ./...
```

### 扩展指南

#### 添加新的搜索功能
1. 在 `domain/` 中定义新的请求/响应模型
2. 在 `repository/search.go` 中实现搜索逻辑
3. 在 `service/` 中添加业务逻辑
4. 在 `handler/` 中添加 HTTP 端点

#### 添加新的分析功能
1. 设计新的聚合查询
2. 在 `repository/analytics.go` 中实现
3. 添加相应的服务和处理器

## 📊 监控和运维

### 健康检查
```bash
# 应用健康状态
curl http://localhost:8080/health

# Elasticsearch 集群状态
curl http://localhost:9200/_cluster/health

# 检查索引状态
curl http://localhost:9200/_cat/indices?v
```

### 日志查看
```bash
# 应用日志
docker-compose logs -f app

# Elasticsearch 日志
docker-compose logs -f elasticsearch

# 所有服务日志
docker-compose logs -f
```

### 性能监控
- **Grafana 面板**: http://localhost:3000
- **Prometheus 指标**: http://localhost:9090
- **Kibana 界面**: http://localhost:5601

### 备份和恢复
```bash
# Elasticsearch 快照备份
curl -X PUT "localhost:9200/_snapshot/backup/snapshot_1"

# PostgreSQL 备份
docker-compose exec postgres pg_dump -U postgres esapp > backup.sql
```

## 🐛 故障排除

### 常见问题

**1. Elasticsearch 启动失败**
```bash
# 检查内存设置
docker-compose logs elasticsearch

# 调整 JVM 堆内存
ES_JAVA_OPTS="-Xms512m -Xmx512m"
```

**2. 连接超时**
```bash
# 检查网络连通性
docker-compose exec app ping elasticsearch

# 检查端口占用
netstat -tulpn | grep :9200
```

**3. 索引创建失败**
```bash
# 检查映射配置
curl -X GET "localhost:9200/documents/_mapping"

# 重新创建索引
curl -X DELETE "localhost:9200/documents"
```

## 🤝 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 支持

如有问题或建议，请提交 [Issue](issues) 或联系维护团队。

---

**ESApp** - 让文档搜索更智能，让数据分析更深入！