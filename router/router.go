// Package router 路由模块
// 负责将请求URL匹配到对应的上游服务
package router

import (
	"gateway/config"
	"strings"
)

// Router 路由器
// 维护路由表，实现URL到服务的映射
type Router struct {
	// 路由表：前缀 -> 服务配置
	// 例如: "/api/user" -> Service{Name: "user-service", Nodes: [...]}
	routes map[string]*config.Service
}

// New 创建路由器
// 参数:
//   services: 服务配置列表
// 返回:
//   *Router: 路由器实例
func New(services []config.Service) *Router {
	r := &Router{
		routes: make(map[string]*config.Service),
	}

	// 构建路由表
	for i := range services {
		svc := &services[i]
		r.routes[svc.Prefix] = svc
	}

	return r
}

// Match 匹配路由（最长前缀匹配）
// 原理：
//   1. 遍历所有路由前缀
//   2. 找到所有匹配的前缀
//   3. 返回最长的那个（更精确）
// 例如：
//   路由表: ["/api", "/api/user", "/api/order"]
//   请求路径: "/api/user/123"
//   匹配结果: "/api/user" (最长匹配)
// 参数:
//   path: 请求路径
// 返回:
//   *config.Service: 匹配到的服务配置，未匹配返回nil
func (r *Router) Match(path string) *config.Service {
	var matched *config.Service
	matchLen := 0

	// 遍历所有路由前缀
	for prefix, svc := range r.routes {
		// 检查路径是否以该前缀开头
		if strings.HasPrefix(path, prefix) {
			// 如果当前前缀更长，更新匹配结果
			if len(prefix) > matchLen {
				matched = svc
				matchLen = len(prefix)
			}
		}
	}

	return matched
}

// AddRoute 动态添加路由
// 功能：支持运行时动态添加新的路由规则
// 参数:
//   service: 服务配置
func (r *Router) AddRoute(service *config.Service) {
	r.routes[service.Prefix] = service
}

// RemoveRoute 动态删除路由
// 功能：支持运行时动态删除路由规则
// 参数:
//   prefix: 路由前缀
func (r *Router) RemoveRoute(prefix string) {
	delete(r.routes, prefix)
}

// GetAllRoutes 获取所有路由
// 功能：用于管理API，查看当前所有路由配置
// 返回:
//   map[string]*config.Service: 路由表
func (r *Router) GetAllRoutes() map[string]*config.Service {
	return r.routes
}
