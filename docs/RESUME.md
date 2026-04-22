# Flux-KV Resume Notes

## Recommended Project Title

高性能分片式分布式 KV 存储系统

## Suggested Tech Stack

Go、gRPC、Protobuf、Etcd、RabbitMQ、Docker Compose、Pprof、Jaeger

## One-Line Description

基于 Go 实现分片式分布式 KV 存储系统，利用 Etcd + 一致性哈希完成多节点稳定路由，并通过 RabbitMQ 构建可选 CDC 异步事件流。

## Resume Version

1. 技术栈：Go、gRPC、Protobuf、Etcd、RabbitMQ、Docker Compose、Pprof、Jaeger  
2. 项目简介：基于 Go 实现分片式分布式 KV 存储系统，对外提供 HTTP/gRPC 接口；基于 Etcd 实现服务注册发现，结合一致性哈希完成 Key 级稳定路由，并通过 RabbitMQ 构建可选 CDC 异步事件流。  
3. 核心工作：  
- 设计 256 分片锁内存存储引擎，基于 `RWMutex` 降低高并发读写场景下的锁竞争，并实现 TTL 过期清理机制。  
- 实现 AOF 持久化与节点重启恢复能力，保证服务异常退出后的数据可恢复性。  
- 基于 Etcd 实现服务注册发现，修正多节点下读写错路由问题，利用一致性哈希保证同一 Key 稳定落到同一节点。  
- 实现 Gateway 到 KV Server 的 HTTP/gRPC 转发链路，并补齐限流、熔断、健康检查、优雅退出等工程化能力。  
- 接入 RabbitMQ 作为可选 CDC 扩展模块，将数据变更日志从主写链路中异步解耦。  
- 使用 Pprof 分析锁竞争与热点路径，结合 Jaeger/OpenTelemetry 进行链路追踪与问题定位。  

## Interview Highlights

- 先讲“为什么不能轮询路由”，再讲一致性哈希。
- 强调 RabbitMQ 是扩展能力，而不是用来掩盖主链路语义问题。
- 把项目定位成“主链路正确 + 工程化可用”，不要上来讲强一致性。

## Honest Boundaries

当前版本不主打以下能力：

- 多副本复制
- 共识协议
- 真正强一致性
- 自动数据迁移与再平衡
