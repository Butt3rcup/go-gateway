// Package discovery 服务发现模块
// 支持动态服务发现，可对接etcd、consul等注册中心
package discovery

import (
	"log"
	"sync"
)

// ServiceNode 服务节点信息
type ServiceNode struct {
	ServiceName string            // 服务名称
	Addr        string            // 节点地址
	Metadata    map[string]string // 元数据（如版本、权重等）
}

// Discovery 服务发现接口
// 不同的注册中心（etcd、consul、nacos）实现此接口
type Discovery interface {
	// Register 注册服务
	Register(node *ServiceNode) error
	// Deregister 注销服务
	Deregister(serviceName, addr string) error
	// GetNodes 获取服务的所有节点
	GetNodes(serviceName string) ([]*ServiceNode, error)
	// Watch 监听服务变化
	Watch(serviceName string, callback func([]*ServiceNode))
	// Close 关闭连接
	Close() error
}

// ==================== 内存实现（用于测试和简单场景）====================

// MemoryDiscovery 基于内存的服务发现（用于测试）
// 生产环境应使用etcd、consul等分布式注册中心
type MemoryDiscovery struct {
	services map[string][]*ServiceNode // 服务名 -> 节点列表
	mu       sync.RWMutex
	watchers map[string][]func([]*ServiceNode) // 服务名 -> 回调函数列表
}

// NewMemoryDiscovery 创建内存服务发现
func NewMemoryDiscovery() *MemoryDiscovery {
	return &MemoryDiscovery{
		services: make(map[string][]*ServiceNode),
		watchers: make(map[string][]func([]*ServiceNode)),
	}
}

// Register 注册服务节点
func (m *MemoryDiscovery) Register(node *ServiceNode) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查节点是否已存在
	nodes := m.services[node.ServiceName]
	for _, n := range nodes {
		if n.Addr == node.Addr {
			// 节点已存在，更新元数据
			n.Metadata = node.Metadata
			log.Printf("服务节点已更新: %s -> %s", node.ServiceName, node.Addr)
			m.notifyWatchers(node.ServiceName)
			return nil
		}
	}

	// 添加新节点
	m.services[node.ServiceName] = append(nodes, node)
	log.Printf("服务节点已注册: %s -> %s", node.ServiceName, node.Addr)

	// 通知监听者
	m.notifyWatchers(node.ServiceName)

	return nil
}

// Deregister 注销服务节点
func (m *MemoryDiscovery) Deregister(serviceName, addr string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	nodes := m.services[serviceName]
	for i, node := range nodes {
		if node.Addr == addr {
			// 删除节点
			m.services[serviceName] = append(nodes[:i], nodes[i+1:]...)
			log.Printf("服务节点已注销: %s -> %s", serviceName, addr)

			// 通知监听者
			m.notifyWatchers(serviceName)
			return nil
		}
	}

	return nil
}

// GetNodes 获取服务的所有节点
func (m *MemoryDiscovery) GetNodes(serviceName string) ([]*ServiceNode, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	nodes := m.services[serviceName]
	// 返回副本，避免外部修改
	result := make([]*ServiceNode, len(nodes))
	copy(result, nodes)
	return result, nil
}

// Watch 监听服务变化
// 当服务节点发生变化时，调用回调函数
func (m *MemoryDiscovery) Watch(serviceName string, callback func([]*ServiceNode)) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.watchers[serviceName] = append(m.watchers[serviceName], callback)

	// 立即触发一次回调，返回当前节点列表
	go func() {
		nodes, _ := m.GetNodes(serviceName)
		callback(nodes)
	}()
}

// notifyWatchers 通知所有监听者
func (m *MemoryDiscovery) notifyWatchers(serviceName string) {
	callbacks := m.watchers[serviceName]
	if len(callbacks) == 0 {
		return
	}

	nodes := make([]*ServiceNode, len(m.services[serviceName]))
	copy(nodes, m.services[serviceName])

	// 异步通知所有监听者
	for _, callback := range callbacks {
		go callback(nodes)
	}
}

// Close 关闭服务发现
func (m *MemoryDiscovery) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.services = make(map[string][]*ServiceNode)
	m.watchers = make(map[string][]func([]*ServiceNode))
	return nil
}

// ==================== 服务发现管理器 ====================

// Manager 服务发现管理器
// 封装服务发现接口，提供统一的访问入口
type Manager struct {
	discovery Discovery
	mu        sync.RWMutex
}

// NewManager 创建服务发现管理器
func NewManager(discovery Discovery) *Manager {
	return &Manager{
		discovery: discovery,
	}
}

// GetNodes 获取服务节点（带缓存）
func (m *Manager) GetNodes(serviceName string) []string {
	nodes, err := m.discovery.GetNodes(serviceName)
	if err != nil {
		log.Printf("获取服务节点失败: %s, error: %v", serviceName, err)
		return nil
	}

	// 转换为地址列表
	addrs := make([]string, 0, len(nodes))
	for _, node := range nodes {
		addrs = append(addrs, node.Addr)
	}
	return addrs
}

// Watch 监听服务变化
func (m *Manager) Watch(serviceName string, callback func([]string)) {
	m.discovery.Watch(serviceName, func(nodes []*ServiceNode) {
		addrs := make([]string, 0, len(nodes))
		for _, node := range nodes {
			addrs = append(addrs, node.Addr)
		}
		callback(addrs)
	})
}

// Register 注册服务
func (m *Manager) Register(serviceName, addr string, metadata map[string]string) error {
	return m.discovery.Register(&ServiceNode{
		ServiceName: serviceName,
		Addr:        addr,
		Metadata:    metadata,
	})
}

// Deregister 注销服务
func (m *Manager) Deregister(serviceName, addr string) error {
	return m.discovery.Deregister(serviceName, addr)
}

// Close 关闭服务发现
func (m *Manager) Close() error {
	return m.discovery.Close()
}
