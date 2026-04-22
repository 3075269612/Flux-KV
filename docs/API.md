# API Reference

## 🌐 Base URL
`http://localhost:8080/api/v1`

## 🔐 Authentication
目前接口为公开访问（Public），但在网关层集成了 **Token Bucket 限流** 机制保护。

---

## 🔑 Key-Value Operations

### 1. Set Value (写入/更新)
将键值对写入目标分片节点。Gateway 会基于 Key 的一致性哈希结果将请求转发到正确的 KV Server。

- **URL**: `/kv`
- **Method**: `POST`
- **Content-Type**: `application/json`

**Request Body**
```json
{
  "key": "user:1001",
  "value": "{\"name\":\"wang\"}"
}
```

**Success Response:**
```json
{
  "message": "success",
  "key": "user:1001",
  "value": "{\"name\":\"wang\"}"
}
```

**Error Response:**
- `429 Too Many Requests`: 触发全局限流
- `503 Service Unavailable`: 触发熔断降级

---

### 2. Get Value (读取)
根据 Key 获取 Value。

- **URL**: `/kv`
- **Method**: `GET`
- **Query Params**:
    - `key`: 目标键名

**Example**:
```bash
curl "http://localhost:8080/api/v1/kv?key=user:1001"
```

**Response:**
```json
{
  "key": "user:1001",
  "value": "{\"name\": \"wang\"}",
  "found": true,
  "shared": false
}
```

**Not Found Response:**
```json
{
  "error": "key not found",
  "key": "user:1001",
  "shared": false
}
```

---

### 3. Delete Value (删除)
删除指定的 Key。

- **URL**: `/kv`
- **Method**: `DELETE`
- **Query Params**:
    - `key`: 目标键名

**Response:**
```json
{
  "message": "deleted",
  "key": "user:1001"
}
```

---

## 🩺 System Check

### Health Probe
用于 K8s 或 Docker Compose 的健康检查探针。

- **URL**: `/health`
- **Method**: `GET`

**Response:**
```json
{
  "status": "ok",
  "message": "pong",
  "system": "Flux-KV-Gateway"
}
```
