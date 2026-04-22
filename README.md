# Flux-KV (分片式分布式 KV 存储系统)

Flux-KV 是一个基于 Go 的分片式分布式 KV 存储系统，对外提供 HTTP/gRPC 访问接口，主链路围绕 `KV Server + Etcd 服务发现 + Gateway + AOF 持久化` 构建。

项目当前聚焦于“单机多节点部署下的稳定 Key 路由与工程化可用性”，RabbitMQ CDC 被保留为可选扩展能力，而不是主存储语义的一部分。

## 🚀 功能特性

### 🏗️ 系统架构

```mermaid
graph TD
    Client[Client / SDK] -->|HTTP/gRPC| Gateway[Flux Gateway]
    
    subgraph Service Discovery
        Etcd[Etcd Registry]
    end
    
    Gateway -- Resolve --> Etcd
    KVNodes -- Register --> Etcd
    
    subgraph Data Plane
    Gateway -->|Consistent Hashing by Key| KVNodes[KV Server Cluster]
        KVNodes -->|RWMutex| Shards[Sharded MemDB]
        KVNodes -->|File IO| AOF[AOF Persistence]
    end

    subgraph Optional Event Extension
        KVNodes -.->|Async| MQ[RabbitMQ]
        MQ --> Consumer[CDC Consumer]
    end
```

### 🛣️ 核心写流程 (Set Sequence)

```mermaid
sequenceDiagram
    participant C as Client
    participant G as Gateway
    participant S as KV Server
    participant DB as MemDB (Sharded)
    participant MQ as RabbitMQ
    
    C->>G: POST /api/v1/kv (Set)
    G->>G: Global Rate Limit / Auth
    G->>G: Resolve target node by key
    G->>S: gRPC Set(Key, Value)
    
    rect rgb(200, 255, 200)
        note right of S: Write Critical Path
        S->>DB: Lock Shard(Key)
        DB-->>S: Locked
        S->>DB: Update Map
        S->>DB: Unlock Shard
    end
    
    S->>S: Async Append AOF
    S-->>G: Returns Success
    G-->>C: 200 OK
    
    rect rgb(240, 240, 240)
        note right of S: Optional CDC Flow
        S-)MQ: Publish Event (Key, Value, Op)
        MQ-)Consumer: Consume Message
    end
```

### 分布式 KV 存储
- **高性能存储**:
  - [x] 基于 sync.RWMutex 的基础存储
  - [x] **分片锁 (Sharded Map) 优化**: 降低高并发写冲突
- **持久化**: 支持 AOF (Append Only File) 持久化与启动恢复。
- **过期机制**: 实现 Lazy + Active 混合过期清理策略。
- **通信协议**: gRPC 为主，HTTP 由 Gateway 转发；自定义 TCP 协议保留为实验接口。
- **路由能力**: 基于一致性哈希实现 Key 到节点的稳定路由。
- **扩展能力**:
  - [x] 可选 CDC 事件流
  - [x] RabbitMQ 集成用于异步解耦

### 微服务网关
- **服务发现**: 集成 Etcd 实现动态服务注册与发现。
- **动态代理**: HTTP 转 gRPC 请求转发。
- **高可用**: 
  - 全局限流 (Token Bucket)
  - 熔断降级 (Hystrix)
  - 按 Key 路由 (Consistent Hashing)
  - 防缓存击穿 (SingleFlight)
- **工程化**:
  - [x] 优雅启停 (Graceful Shutdown)
  - [x] Docker Compose 全栈容器化编排
- **可观测性**: 集成 OpenTelemetry/Jaeger 链路追踪与 Prometheus 指标监控。

## 🛠️ 快速开始

### 前置条件
- Go 1.22+
- Etcd (用于服务发现)
- Jaeger (可选，用于链路追踪)

### 运行服务端 (KV Server)
```bash
go run ./cmd/server
```

### 运行网关 (Gateway)
```bash
go run ./cmd/gateway
```

### 运行客户端测试
```bash
go run ./cmd/experimental_client
```

## 🐳 Docker 快速部署 (推荐)

本项目支持 Docker Compose 一键拉起完整环境 (Etcd + KV Nodes + Gateway + 可选 RabbitMQ/CDC + Jaeger)。
详细的操作指南、集群扩容和运维命令请参考 [Docker 部署手册](docs/DOCKER.md)。

### 1. 构建并启动集群
```bash
docker-compose up --build -d
```

### 2. 查看节点状态
```bash
docker-compose ps
```

### 3. 操作验证
```bash
# 写入数据 (HTTP -> Gateway -> KV Node)
curl -X POST http://localhost:8080/api/v1/kv \
  -H "Content-Type: application/json" \
  -d '{"key":"hello","value":"world"}'

# 读取数据
curl "http://localhost:8080/api/v1/kv?key=hello"

# 验证可选 CDC 异步日志
docker logs -f flux-cdc-consumer
```

### 4. 访问管理后台
- **Jaeger UI**: http://localhost:16686
- **RabbitMQ**: http://localhost:15672 (User: fluxadmin / Pass: flux2026secure)

## 📊 性能表现

我们针对系统的核心组件进行了基准测试，重点关注写密集型场景、分片锁竞争和 Gateway 到存储节点的路由行为。

详细的压测数据和分析报告请参阅 [性能测试报告](PERFORMANCE.md)。

## 📘 接口文档

详细的 API 接口定义、参数说明和错误码请参阅 [API 参考文档](docs/API.md)。

## 📝 目录结构
```
├── api/            # IDL 定义 (Proto/gRPC)
├── cmd/            # 主程序入口 (Gateway, Server, CDC Consumer)
├── configs/        # 配置文件
├── internal/       # 主链路私有业务逻辑
│   ├── core/       #存储引擎核心 (MemDB)
│   ├── gateway/    # 网关核心逻辑
│   └── service/    # gRPC 服务实现
├── experimental/   # 实验性模块（TCP 协议等）
├── cmd/experimental_* # 调试/压测入口
├── pkg/            # 公共库 (Client, Logger, Discovery)
├── scripts/        # 测试与运维脚本
└── tools/          # 工具集
```

## 📐 设计说明

更完整的主链路与模块边界说明见 [架构说明](docs/ARCHITECTURE.md)。
项目演进与面试叙事建议见 [ROADMAP](docs/ROADMAP.md)。
