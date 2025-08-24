# ESApp 部署指南

## 生产环境部署

### 系统要求

#### 硬件要求
- **CPU**: 4核心以上
- **内存**: 8GB以上（推荐16GB）
- **存储**: SSD 50GB以上
- **网络**: 千兆网络

#### 软件要求
- **操作系统**: Ubuntu 20.04+ / CentOS 7+ / RHEL 8+
- **Docker**: 20.10+
- **Docker Compose**: 2.0+

### 部署步骤

#### 1. 环境准备

```bash
# 更新系统
sudo apt update && sudo apt upgrade -y

# 安装Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# 安装Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# 配置Docker用户组
sudo usermod -aG docker $USER
newgrp docker
```

#### 2. 系统优化

```bash
# 增加虚拟内存限制（Elasticsearch需要）
echo 'vm.max_map_count=262144' | sudo tee -a /etc/sysctl.conf
sudo sysctl -p

# 增加文件描述符限制
echo '* soft nofile 65536' | sudo tee -a /etc/security/limits.conf
echo '* hard nofile 65536' | sudo tee -a /etc/security/limits.conf

# 优化TCP参数
echo 'net.core.somaxconn = 65535' | sudo tee -a /etc/sysctl.conf
echo 'net.ipv4.tcp_max_syn_backlog = 65535' | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

#### 3. 应用部署

```bash
# 克隆代码
git clone <repository-url>
cd esapp

# 配置生产环境变量
cp config.yaml config.prod.yaml

# 编辑生产配置
vim config.prod.yaml

# 启动服务
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

### 生产环境配置

#### docker-compose.prod.yml
```yaml
version: '3.8'

services:
  elasticsearch:
    deploy:
      resources:
        limits:
          memory: 4g
        reservations:
          memory: 2g
    environment:
      - "ES_JAVA_OPTS=-Xms2g -Xmx2g"
      - cluster.name=esapp-prod
      - node.name=es-node-1
      - discovery.seed_hosts=elasticsearch
      - cluster.initial_master_nodes=es-node-1
      - bootstrap.memory_lock=true
    ulimits:
      memlock:
        soft: -1
        hard: -1
      nofile:
        soft: 65536
        hard: 65536
    volumes:
      - /opt/esapp/elasticsearch:/usr/share/elasticsearch/data

  postgres:
    environment:
      - POSTGRES_PASSWORD=your_secure_password
    volumes:
      - /opt/esapp/postgres:/var/lib/postgresql/data
    deploy:
      resources:
        limits:
          memory: 2g

  redis:
    command: redis-server --maxmemory 1g --maxmemory-policy allkeys-lru
    volumes:
      - /opt/esapp/redis:/data

  app:
    deploy:
      replicas: 2
      resources:
        limits:
          memory: 1g
      restart_policy:
        condition: on-failure
        delay: 5s
        max_attempts: 3
```

#### 配置文件 config.prod.yaml
```yaml
server:
  port: "8080"

database:
  host: "postgres"
  port: "5432"
  user: "postgres"
  password: "your_secure_password"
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

### 高可用部署

#### Elasticsearch 集群部署
```yaml
version: '3.8'

services:
  elasticsearch-master:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.11.0
    environment:
      - node.name=es-master
      - cluster.name=esapp-cluster
      - node.roles=master
      - discovery.seed_hosts=es-master,es-data-1,es-data-2
      - cluster.initial_master_nodes=es-master
    volumes:
      - es-master-data:/usr/share/elasticsearch/data

  elasticsearch-data-1:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.11.0
    environment:
      - node.name=es-data-1
      - cluster.name=esapp-cluster
      - node.roles=data,ingest
      - discovery.seed_hosts=es-master,es-data-1,es-data-2
      - cluster.initial_master_nodes=es-master
    volumes:
      - es-data-1-data:/usr/share/elasticsearch/data

  elasticsearch-data-2:
    image: docker.elastic.co/elasticsearch/elasticsearch:8.11.0
    environment:
      - node.name=es-data-2
      - cluster.name=esapp-cluster
      - node.roles=data,ingest
      - discovery.seed_hosts=es-master,es-data-1,es-data-2
      - cluster.initial_master_nodes=es-master
    volumes:
      - es-data-2-data:/usr/share/elasticsearch/data

volumes:
  es-master-data:
  es-data-1-data:
  es-data-2-data:
```

### 负载均衡配置

#### Nginx 配置
```nginx
upstream esapp_backend {
    least_conn;
    server app1:8080 max_fails=3 fail_timeout=30s;
    server app2:8080 max_fails=3 fail_timeout=30s;
    server app3:8080 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://esapp_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }

    # 健康检查端点
    location /health {
        access_log off;
        proxy_pass http://esapp_backend/health;
    }
}
```

### SSL/TLS 配置

```nginx
server {
    listen 443 ssl http2;
    server_name your-domain.com;

    ssl_certificate /path/to/your/certificate.crt;
    ssl_certificate_key /path/to/your/private.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;

    location / {
        proxy_pass http://esapp_backend;
        # ... proxy settings
    }
}
```

### 监控部署

#### Prometheus 配置 (prometheus.prod.yml)
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "rules/*.yml"

scrape_configs:
  - job_name: 'esapp'
    static_configs:
      - targets: ['app1:8080', 'app2:8080', 'app3:8080']
    
  - job_name: 'elasticsearch'
    static_configs:
      - targets: ['elasticsearch:9200']
    
  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres_exporter:9187']
    
  - job_name: 'redis'
    static_configs:
      - targets: ['redis_exporter:9121']

alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

#### Grafana 数据源配置
```json
{
  "name": "Prometheus",
  "type": "prometheus",
  "url": "http://prometheus:9090",
  "access": "proxy",
  "basicAuth": false
}
```

### 安全配置

#### 防火墙设置
```bash
# 只允许必要端口
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable
```

#### 容器安全
```yaml
services:
  app:
    security_opt:
      - no-new-privileges:true
    read_only: true
    tmpfs:
      - /tmp:noexec,nosuid,size=100m
    user: "1001:1001"
```

### 备份策略

#### 自动备份脚本
```bash
#!/bin/bash

BACKUP_DIR="/opt/backups"
DATE=$(date +%Y%m%d_%H%M%S)

# 创建备份目录
mkdir -p $BACKUP_DIR

# Elasticsearch 快照备份
curl -X PUT "localhost:9200/_snapshot/backup/snapshot_$DATE?wait_for_completion=true"

# PostgreSQL 备份
docker-compose exec -T postgres pg_dump -U postgres esapp > $BACKUP_DIR/postgres_$DATE.sql

# 压缩备份
tar -czf $BACKUP_DIR/esapp_backup_$DATE.tar.gz $BACKUP_DIR/postgres_$DATE.sql

# 删除7天前的备份
find $BACKUP_DIR -name "*.tar.gz" -mtime +7 -delete

# 上传到云存储（可选）
# aws s3 cp $BACKUP_DIR/esapp_backup_$DATE.tar.gz s3://your-backup-bucket/
```

#### 定时备份 (crontab)
```bash
# 每天凌晨2点备份
0 2 * * * /opt/esapp/scripts/backup.sh
```

### 性能调优

#### Elasticsearch 调优
```bash
# 调整 JVM 堆内存（生产环境推荐设置为物理内存的50%）
ES_JAVA_OPTS="-Xms4g -Xmx4g"

# 禁用交换内存
bootstrap.memory_lock: true

# 调整刷新间隔
index.refresh_interval: 30s

# 调整合并策略
index.merge.policy.max_merge_at_once: 10
index.merge.policy.segments_per_tier: 10
```

#### 应用调优
```yaml
services:
  app:
    environment:
      - GOMAXPROCS=4
      - GOGC=100
    deploy:
      resources:
        limits:
          cpus: '2.0'
          memory: 2g
        reservations:
          cpus: '1.0'
          memory: 1g
```

### 故障恢复

#### 服务恢复脚本
```bash
#!/bin/bash

echo "检查服务状态..."
docker-compose ps

echo "重启失败的服务..."
docker-compose restart $(docker-compose ps -q --status=exited)

echo "检查日志..."
docker-compose logs --tail=50

echo "验证服务健康状态..."
curl -f http://localhost:8080/health || echo "应用服务异常"
curl -f http://localhost:9200/_cluster/health || echo "Elasticsearch异常"
```

### 更新部署

#### 蓝绿部署脚本
```bash
#!/bin/bash

# 构建新版本镜像
docker build -t esapp:new .

# 启动新实例
docker-compose -f docker-compose.yml -f docker-compose.new.yml up -d app-new

# 健康检查
for i in {1..30}; do
    if curl -f http://localhost:8081/health; then
        echo "新版本健康检查通过"
        break
    fi
    sleep 5
done

# 切换流量
# 更新负载均衡配置...

# 停止旧版本
docker-compose stop app
docker-compose rm -f app

# 重命名新版本
docker-compose -f docker-compose.yml -f docker-compose.new.yml stop app-new
# ... 重新配置为主服务
```

### 监控告警

#### 告警规则 (alerts.yml)
```yaml
groups:
- name: esapp.rules
  rules:
  - alert: ApplicationDown
    expr: up{job="esapp"} == 0
    for: 1m
    labels:
      severity: critical
    annotations:
      summary: "ESApp instance is down"
      
  - alert: ElasticsearchClusterUnhealthy
    expr: elasticsearch_cluster_health_status{color="red"} == 1
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "Elasticsearch cluster is unhealthy"
      
  - alert: HighResponseTime
    expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 1
    for: 5m
    labels:
      severity: warning
    annotations:
      summary: "High response time detected"
```

这个部署指南提供了从开发到生产环境的完整部署方案，包括高可用、安全、监控等各个方面的配置。