// Package proxy 反向代理核心模块
// 整合所有模块，实现完整的网关功能
package proxy

import (
	"fmt"
	"gateway/circuitbreaker"
	"gateway/config"
	"gateway/health"
	"gateway/loadbalance"
	"gateway/middleware"
	"gateway/router"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

// Gateway 网关主体
// 整合路由、负载均衡、中间件、健康检查、熔断器等所有功能
type Gateway struct {
	cfg            *config.Config                       // 配置
	router         *router.Router                       // 路由器
	lbMap          map[string]loadbalance.LoadBalancer  // 负载均衡器映射表
	healthChecker  *health.Checker                      // 健康检查器
	cbManager      *circuitbreaker.Manager              // 熔断器管理器
}

// NewGateway 创建网关实例
func NewGateway(cfg *config.Config) *Gateway {
	// 为每个服务创建负载均衡器
	lbMap := make(map[string]loadbalance.LoadBalancer)
	for _, svc := range cfg.Services {
		lbMap[svc.Name] = loadbalance.New(svc.LBStrategy)
	}

	// 创建健康检查器
	healthChecker := health.NewChecker(
		10*time.Second, // 检查间隔
		3*time.Second,  // 超时时间
		3,              // 最大失败次数
		"/health",      // 健康检查路径
	)

	// 为所有服务节点添加健康检查
	for _, svc := range cfg.Services {
		if svc.HealthCheck {
			for _, node := range svc.Nodes {
				healthChecker.AddNode(node)
			}
		}
	}

	// 启动健康检查（后台goroutine）
	go healthChecker.Start()

	return &Gateway{
		cfg:           cfg,
		router:        router.New(cfg.Services),
		lbMap:         lbMap,
		healthChecker: healthChecker,
		cbManager:     circuitbreaker.NewManager(),
	}
}

// ServeHTTP 实现http.Handler接口，处理所有入站请求
// 这是网关的核心处理流程：
//   1. 路由匹配：根据URL找到对应的服务
//   2. 构建中间件链：日志、限流、鉴权等
//   3. 负载均衡：选择健康的后端节点
//   4. 熔断保护：防止故障扩散
//   5. 反向代理：转发请求到上游服务
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// ==================== 1. 路由匹配 ====================
	svc := g.router.Match(r.URL.Path)
	if svc == nil {
		http.Error(w, "Service Not Found", http.StatusNotFound)
		return
	}

	// ==================== 2. 构建中间件链 ====================
	mws := []middleware.HandlerFunc{
		middleware.Recovery, // 恢复panic
		middleware.Logger,   // 日志记录
		middleware.CORS,     // 跨域处理
	}

	// 限流中间件
	if svc.RateLimit > 0 {
		mws = append(mws, middleware.RateLimiter(svc.Name, svc.RateLimit))
	}

	// 鉴权中间件
	if svc.AuthRequired {
		mws = append(mws, middleware.Auth)
	}

	// ==================== 3. 最终Handler：负载均衡 + 反向代理 ====================
	finalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 获取健康节点列表
		nodes := svc.Nodes
		if svc.HealthCheck {
			nodes = g.healthChecker.GetHealthyNodes(svc.Nodes)
			if len(nodes) == 0 {
				http.Error(w, "No Healthy Backend", http.StatusServiceUnavailable)
				return
			}
		}

		// 负载均衡选择节点
		lb := g.lbMap[svc.Name]
		node, err := lb.Next(nodes)
		if err != nil {
			http.Error(w, "No Available Backend", http.StatusBadGateway)
			return
		}

		// 熔断保护
		if svc.CircuitBreak {
			cb := g.cbManager.GetOrCreate(
				svc.Name,
				10,             // 半开状态最大请求数
				30*time.Second, // 统计窗口
				60*time.Second, // 打开状态持续时间
				5,              // 失败阈值
			)

			// 使用熔断器包装请求
			err := cb.Call(func() error {
				return g.proxyRequest(w, r, node)
			})

			if err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				return
			}
		} else {
			// 不使用熔断器，直接代理
			if err := g.proxyRequest(w, r, node); err != nil {
				http.Error(w, "Proxy Error", http.StatusBadGateway)
			}
		}
	})

	// ==================== 4. 执行中间件链 ====================
	middleware.NewChain(mws...).Then(finalHandler).ServeHTTP(w, r)
}

// proxyRequest 反向代理请求到上游服务
// 参数:
//   w: HTTP响应写入器
//   r: HTTP请求
//   node: 目标节点地址
// 返回:
//   error: 代理失败时返回错误
func (g *Gateway) proxyRequest(w http.ResponseWriter, r *http.Request, node string) error {
	// 构建目标URL
	target, err := url.Parse(fmt.Sprintf("http://%s", node))
	if err != nil {
		return err
	}

	// 创建反向代理
	proxy := httputil.NewSingleHostReverseProxy(target)

	// 自定义Director：修改请求
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		// 添加自定义请求头
		req.Header.Set("X-Forwarded-For", r.RemoteAddr)
		req.Header.Set("X-Gateway", "go-gateway/1.0")
		req.Header.Set("X-Real-IP", r.RemoteAddr)
	}

	// 自定义ErrorHandler：处理代理错误
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("代理错误: %v", err)
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	}

	// 执行反向代理
	proxy.ServeHTTP(w, r)
	return nil
}

// Run 启动网关
func (g *Gateway) Run() error {
	addr := ":" + g.cfg.Port
	log.Printf("网关启动成功，监听地址: %s", addr)
	return http.ListenAndServe(addr, g)
}

// Stop 停止网关
func (g *Gateway) Stop() {
	// 停止健康检查
	g.healthChecker.Stop()
	log.Println("网关已停止")
}

// GetStats 获取网关统计信息（用于监控）
func (g *Gateway) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	// 健康检查状态
	stats["health"] = g.healthChecker.GetAllStatus()

	// 熔断器状态
	breakers := g.cbManager.GetAll()
	cbStats := make(map[string]interface{})
	for name, cb := range breakers {
		cbStats[name] = cb.GetStats()
	}
	stats["circuit_breakers"] = cbStats

	// 路由信息
	routes := g.router.GetAllRoutes()
	routeStats := make(map[string]string)
	for prefix, svc := range routes {
		routeStats[prefix] = svc.Name
	}
	stats["routes"] = routeStats

	return stats
}
