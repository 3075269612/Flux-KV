# Flux-KV Architecture

## Product Boundary

Flux-KV 当前以如下主链路为核心：

- `KV Server`: 持有本地分片内存存储与 AOF 持久化
- `Gateway`: 提供 HTTP 接口，并将请求转发到 gRPC KV 节点
- `Etcd`: 负责服务注册与发现
- `Consistent Hashing`: 负责将同一 Key 稳定路由到同一节点

以下能力被视为扩展或实验层：

- `RabbitMQ CDC`: 可选异步事件流，不影响主存储语义
- `experimental/protocol`: 自定义 TCP 文本协议，用于实验和调试
- `cmd/experimental_client`: 调试/演示客户端
- `cmd/experimental_benchmark`: 独立压测入口

## Request Flow

1. 客户端向 Gateway 发起 HTTP 请求。
2. Gateway 从本地维护的节点列表中，基于 Key 执行一致性哈希。
3. Gateway 将请求转发到目标 KV Server 的 gRPC 接口。
4. KV Server 将数据写入分片内存库，并追加 AOF。
5. 如果启用 CDC，KV Server 会将变更异步投递到 RabbitMQ。

## Current Non-Goals

当前版本不尝试解决以下问题：

- 多副本复制
- 共识协议
- 跨节点事务
- 真正的强一致性
- 节点扩缩容后的自动数据迁移

## Refactor Direction

当前重构优先级如下：

1. 补齐正式 `cmd/server` 入口。
2. 确保 Gateway 按 Key 稳定路由，而不是轮询。
3. 对齐 API 语义、文档和测试。
4. 将 CDC 明确为异步扩展能力。
5. 将实验模块移出主链路目录，降低仓库认知负担。
