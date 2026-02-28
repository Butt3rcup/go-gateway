# Go 微服务网关

基于 Go 语言实现的高性能微服务网关，支持反向代理、负载均衡、限流、鉴权、健康检查、熔断器等核心功能。

## 项目特性

- **反向代理**：基于 `net/http/httputil.ReverseProxy` 实现高性能反向代理
- **负载均衡**：支持轮询、随机、加权轮询等多种策略
- **中间件链**：灵活的中间件机制，支持日志、限流、鉴权、CORS、恢复等
- **健康检查**：定期探测后端节点，自动摘除故障节点
- **熔断器**：实现三态熔断器模式，防止故障扩散
- **服务发现**：支持动态服务发现（可对接 etcd、consul）
- **路由匹配**：最长前缀匹配算法
- **优雅关闭**：支持信号监听和优雅关闭

## 项目结构

```
go-gateway/
├── main.go                 # 主入口
├── config.yaml             # 配置文件
├── config/                 # 配置管理模块
│   └── config.go
├── proxy/                  # 反向代理核心
│   └── gateway.go
├── router/                 # 路由模块
│   └── router.go
├── loadbalance/            # 负载均衡模块
│   └── loadbalance.go
├── middleware/             # 中间件模块
│   └── middleware.go
├── health/                 # 健康检查模块
│   └── health.go
├── circuitbreaker/         # 熔断器模块
│   └── circuitbreaker.go
├── discovery/              # 服务发现模块
│   └── discovery.go
└── examples/               # 示例上游服务
    ├── user_service.go
    ├── order_service.go
    └── product_service.go
```

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 启动测试服务

在不同终端启动多个上游服务：

```bash
# 启动用户服务（两个实例）
go run examples/user_service.go -port 8081
go run examples/user_service.go -port 8082

# 启动订单服务（两个实例）
go run examples/order_service.go -port 9081
go run examples/order_service.go -port 9082

# 启动商品服务
go run examples/product_service.go -port 7081
```

### 3. 启动网关

```bash
go run main.go -config config.yaml
```

### 4. 测试请求

```bash
# 测试用户服务（需要鉴权）
curl -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list

# 测试订单服务（需要鉴权）
curl -H "Authorization: Bearer test-token" http://localhost:8080/api/order/list

# 测试商品服务（无需鉴权）
curl http://localhost:8080/api/product/list

# 测试负载均衡（多次请求观察 server 字段变化）
for i in {1..10}; do
  curl -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list | grep server
done
```

## 配置说明

`config.yaml` 配置文件示例：

```yaml
port: "8080"  # 网关监听端口

services:
  - name: user-service
    prefix: /api/user              # 路由前缀
    nodes:                         # 后端节点列表
      - "127.0.0.1:8081"
      - "127.0.0.1:8082"
    lb_strategy: round_robin       # 负载均衡策略
    rate_limit: 100                # QPS限流
    auth_required: true            # 是否需要鉴权
    health_check: true             # 是否启用健康检查
    circuit_break: true            # 是否启用熔断器
```

### 配置项说明

- `port`: 网关监听端口
- `services`: 上游服务列表
  - `name`: 服务名称
  - `prefix`: 路由前缀（最长前缀匹配）
  - `nodes`: 后端节点地址列表
  - `lb_strategy`: 负载均衡策略（`round_robin`/`random`/`weighted`）
  - `rate_limit`: QPS限流，0表示不限流
  - `auth_required`: 是否需要鉴权（检查 `Authorization` 头）
  - `health_check`: 是否启用健康检查
  - `circuit_break`: 是否启用熔断器

## 核心模块说明

### 1. 反向代理（proxy）

整合所有模块，实现完整的网关功能。处理流程：

```
请求 -> 路由匹配 -> 中间件链 -> 负载均衡 -> 熔断保护 -> 反向代理 -> 响应
```

### 2. 负载均衡（loadbalance）

支持三种策略：
- **轮询（round_robin）**：使用原子计数器实现线程安全的轮询
- **随机（random）**：随机选择节点
- **加权轮询（weighted）**：平滑加权轮询算法

### 3. 中间件（middleware）

采用洋葱模型，支持：
- **Logger**：记录请求日志
- **RateLimiter**：基于令牌桶的限流
- **Auth**：Bearer Token 鉴权
- **CORS**：跨域处理
- **Recovery**：panic 恢复

### 4. 健康检查（health）

- 定期探测后端节点的 `/health` 接口
- 连续失败超过阈值自动摘除
- 节点恢复后自动加回

### 5. 熔断器（circuitbreaker）

实现三态熔断器模式：
- **Closed（关闭）**：正常工作，统计错误率
- **Open（打开）**：错误率超过阈值，拒绝所有请求
- **HalfOpen（半开）**：超时后尝试恢复

### 6. 服务发现（discovery）

提供服务发现接口，支持：
- 内存实现（用于测试）
- 可扩展对接 etcd、consul、nacos 等注册中心

## 架构图

```
                    ┌─────────────────┐
                    │   客户端请求     │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   网关 (8080)   │
                    └────────┬────────┘
                             │
        ┌────────────────────┼────────────────────┐
        │                    │                    │
┌───────▼────────┐  ┌───────▼────────┐  ┌───────▼────────┐
│  用户服务       │  │  订单服务       │  │  商品服务       │
│  8081, 8082    │  │  9081, 9082    │  │  7081          │
└────────────────┘  └────────────────┘  └────────────────┘
```

## 扩展功能

### 添加新的负载均衡策略

在 `loadbalance/loadbalance.go` 中实现 `LoadBalancer` 接口：

```go
type CustomBalancer struct {
    // 自定义字段
}

func (c *CustomBalancer) Next(nodes []string) (string, error) {
    // 实现自定义逻辑
}
```

### 添加新的中间件

在 `middleware/middleware.go` 中添加：

```go
func CustomMiddleware(w http.ResponseWriter, r *http.Request, next http.Handler) {
    // 前置处理
    next.ServeHTTP(w, r)
    // 后置处理
}
```

### 对接 etcd 服务发现

实现 `discovery.Discovery` 接口：

```go
type EtcdDiscovery struct {
    client *clientv3.Client
}

func (e *EtcdDiscovery) Register(node *ServiceNode) error {
    // 实现注册逻辑
}

func (e *EtcdDiscovery) GetNodes(serviceName string) ([]*ServiceNode, error) {
    // 实现获取节点逻辑
}
```

## 性能优化建议

1. **连接池**：使用 `http.Transport` 配置连接池
2. **缓存**：对路由匹配结果进行缓存
3. **异步日志**：使用异步日志库（如 zap）
4. **监控指标**：集成 Prometheus 监控
5. **限流算法**：根据场景选择合适的限流算法

## 生产环境部署

1. **配置优化**：调整健康检查间隔、熔断器阈值等参数
2. **日志收集**：集成 ELK 或 Loki 日志系统
3. **监控告警**：集成 Prometheus + Grafana
4. **高可用**：部署多个网关实例，使用 Nginx/LVS 做负载均衡
5. **安全加固**：启用 HTTPS、添加 IP 白名单、限制请求大小等

## 常见问题

### 1. 健康检查失败

检查上游服务是否实现了 `/health` 接口，返回 200 状态码。

### 2. 鉴权失败

确保请求头包含 `Authorization: Bearer <token>` 格式的 Token。

### 3. 限流触发

调整 `config.yaml` 中的 `rate_limit` 参数，或优化客户端请求频率。

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！
