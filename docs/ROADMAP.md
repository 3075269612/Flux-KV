# Flux-KV Roadmap

## Current Positioning

Flux-KV 当前已经收敛为一个适合后端岗位展示的项目主线：

- 主链路：`Gateway + Etcd + KV Server + AOF`
- 可选扩展：`RabbitMQ CDC`
- 实验模块：`experimental/protocol`、`cmd/experimental_client`、`cmd/experimental_benchmark`

这个边界适合简历、面试和后续继续演进。

## Resume Narrative

建议对外讲述顺序如下：

1. 先讲问题：多节点下如何保证同一 Key 稳定落到同一存储节点。
2. 再讲主解法：Etcd 服务发现 + 一致性哈希路由 + 分片内存存储 + AOF 恢复。
3. 然后讲工程化：限流、熔断、优雅退出、Docker Compose、链路追踪。
4. 最后讲扩展能力：RabbitMQ CDC 作为异步解耦旁路，而不是主链路依赖。

## Near-Term Tasks

- 为 Docker Compose 增加一组更自动化的 smoke test 脚本。
- 给 CDC 增加更清晰的启停与降级说明。
- 为 Gateway 和 Server 增加更完整的集成测试。

## Mid-Term Tasks

- 抽象存储接口，为未来引入副本或磁盘后端做准备。
- 设计节点扩缩容后的数据迁移方案。
- 为 CDC 引入更明确的重试、幂等和失败处理策略。

## Explicit Non-Goals For Now

- 共识协议
- 真正的强一致性
- 跨节点事务
- 自动再平衡的数据迁移

## Interview Framing

如果面试官追问“为什么有 MQ，但又说它不是主链路”，回答应当是：

RabbitMQ 在这个项目里是有意设计成异步扩展能力的。主存储语义先保证正确路由、基本持久化和工程可用性；CDC 则作为旁路用于事件分发和后续扩展，避免把系统主路径和扩展职责混在一起。
