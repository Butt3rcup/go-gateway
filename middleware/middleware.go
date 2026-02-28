// Package middleware 中间件模块
// 实现网关的各种中间件：日志、限流、鉴权等
package middleware

import (
	"log"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// HandlerFunc 中间件处理函数类型
// 参数:
//   w: HTTP响应写入器
//   r: HTTP请求
//   next: 下一个处理器（中间件链或最终Handler）
type HandlerFunc func(w http.ResponseWriter, r *http.Request, next http.Handler)

// ==================== 中间件链 ====================

// Chain 中间件链，用于串联多个中间件
// 执行顺序：中间件1 -> 中间件2 -> ... -> 最终Handler
// 类似洋葱模型：请求从外到内，响应从内到外
type Chain struct {
	middlewares []HandlerFunc
}

// NewChain 创建中间件链
func NewChain(mws ...HandlerFunc) *Chain {
	return &Chain{middlewares: mws}
}

// Then 将中间件链应用到最终Handler
// 原理：从后向前包装，保证执行顺序从前到后
func (c *Chain) Then(final http.Handler) http.Handler {
	// 从最后一个中间件开始向前包装
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		mw := c.middlewares[i]
		next := final
		// 闭包捕获当前中间件和下一个Handler
		final = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mw(w, r, next)
		})
	}
	return final
}

// ==================== 日志中间件 ====================

// Logger 日志中间件
// 功能：记录每个请求的方法、路径、耗时
// 格式：[方法] 路径 耗时
func Logger(w http.ResponseWriter, r *http.Request, next http.Handler) {
	start := time.Now()
	// 执行下一个处理器
	next.ServeHTTP(w, r)
	// 请求完成后记录日志
	log.Printf("[%s] %s %v", r.Method, r.URL.Path, time.Since(start))
}

// ==================== 限流中间件 ====================

// 全局限流器映射表，每个服务独立维护一个限流器
var (
	limiters   = make(map[string]*rate.Limiter)
	limitersMu sync.Mutex // 保护limiters的并发访问
)

// RateLimiter 限流中间件（基于令牌桶算法）
// 原理：
//   1. 令牌桶以固定速率生成令牌
//   2. 每个请求需要消耗一个令牌
//   3. 令牌不足时拒绝请求
// 参数:
//   serviceKey: 服务标识，用于区分不同服务的限流器
//   qps: 每秒允许的最大请求数
// 返回:
//   HandlerFunc: 限流中间件函数
func RateLimiter(serviceKey string, qps int) HandlerFunc {
	// 初始化限流器（懒加载）
	limitersMu.Lock()
	if _, ok := limiters[serviceKey]; !ok {
		// rate.NewLimiter(r, b):
		//   r: 每秒生成令牌数（QPS）
		//   b: 桶容量（允许突发流量，设为QPS的2倍）
		limiters[serviceKey] = rate.NewLimiter(rate.Limit(qps), qps*2)
	}
	limitersMu.Unlock()

	return func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		l := limiters[serviceKey]
		// Allow() 尝试消耗一个令牌
		if !l.Allow() {
			// 令牌不足，返回429状态码
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		// 令牌充足，继续处理
		next.ServeHTTP(w, r)
	}
}

// ==================== 鉴权中间件 ====================

// Auth 鉴权中间件
// 功能：验证请求头中的Authorization Token
// 格式：Authorization: Bearer <token>
// 实际项目中应该：
//   1. 解析JWT Token
//   2. 验证签名和过期时间
//   3. 查询Redis/数据库验证Token有效性
func Auth(w http.ResponseWriter, r *http.Request, next http.Handler) {
	// 从请求头获取Token
	token := r.Header.Get("Authorization")
	if token == "" || !validateToken(token) {
		// Token无效，返回401状态码
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Token有效，继续处理
	next.ServeHTTP(w, r)
}

// validateToken 验证Token有效性（简化版）
// 实际项目中应该：
//   1. 解析JWT Token
//   2. 验证签名
//   3. 检查过期时间
//   4. 查询数据库/Redis验证Token状态
func validateToken(token string) bool {
	// 简单验证：检查是否以"Bearer "开头
	return len(token) > 7 && token[:7] == "Bearer "
}

// ==================== CORS中间件 ====================

// CORS 跨域资源共享中间件
// 功能：处理跨域请求，添加CORS响应头
func CORS(w http.ResponseWriter, r *http.Request, next http.Handler) {
	// 设置CORS响应头
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	// 处理预检请求（OPTIONS）
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// 继续处理实际请求
	next.ServeHTTP(w, r)
}

// ==================== 恢复中间件 ====================

// Recovery 恢复中间件
// 功能：捕获panic，避免整个服务崩溃
func Recovery(w http.ResponseWriter, r *http.Request, next http.Handler) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("Panic recovered: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}()
	next.ServeHTTP(w, r)
}
