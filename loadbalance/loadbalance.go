// Package loadbalance 负载均衡模块
// 实现多种负载均衡策略：轮询、随机、加权轮询
package loadbalance

import (
	"errors"
	"math/rand"
	"sync/atomic"
)

// LoadBalancer 负载均衡器接口
// 所有负载均衡策略都需要实现此接口
type LoadBalancer interface {
	// Next 从节点列表中选择一个节点
	// 参数:
	//   nodes: 可用节点列表
	// 返回:
	//   string: 选中的节点地址
	//   error: 无可用节点时返回错误
	Next(nodes []string) (string, error)
}

// ==================== 轮询负载均衡 ====================

// RoundRobinBalancer 轮询负载均衡器
// 原理：维护一个原子计数器，每次请求时自增并对节点数取模
// 优点：请求分配均匀，无状态
// 适用场景：后端节点性能相近
type RoundRobinBalancer struct {
	counter uint64 // 原子计数器，保证并发安全
}

// Next 轮询选择下一个节点
func (r *RoundRobinBalancer) Next(nodes []string) (string, error) {
	if len(nodes) == 0 {
		return "", errors.New("no available nodes")
	}
	// 原子自增计数器，避免并发问题
	// 对节点数取模得到索引
	idx := atomic.AddUint64(&r.counter, 1) % uint64(len(nodes))
	return nodes[idx], nil
}

// ==================== 随机负载均衡 ====================

// RandomBalancer 随机负载均衡器
// 原理：每次请求随机选择一个节点
// 优点：实现简单，分布较均匀
// 适用场景：对顺序无要求的场景
type RandomBalancer struct{}

// Next 随机选择一个节点
func (r *RandomBalancer) Next(nodes []string) (string, error) {
	if len(nodes) == 0 {
		return "", errors.New("no available nodes")
	}
	// 生成随机索引
	return nodes[rand.Intn(len(nodes))], nil
}

// ==================== 加权轮询负载均衡 ====================

// WeightedNode 带权重的节点
type WeightedNode struct {
	Addr   string // 节点地址
	Weight int    // 权重值，越大被选中概率越高
}

// WeightedRoundRobinBalancer 加权轮询负载均衡器
// 原理：平滑加权轮询算法（Smooth Weighted Round-Robin）
// 每个节点维护当前权重，每次选择当前权重最大的节点，
// 然后将其当前权重减去总权重，所有节点当前权重加上配置权重
// 优点：分配平滑，不会出现连续选中同一节点的情况
// 适用场景：后端节点性能差异较大
type WeightedRoundRobinBalancer struct {
	nodes       []*WeightedNode // 节点列表
	totalWeight int             // 总权重
}

// NewWeightedRoundRobinBalancer 创建加权轮询负载均衡器
func NewWeightedRoundRobinBalancer(nodes []*WeightedNode) *WeightedRoundRobinBalancer {
	total := 0
	for _, node := range nodes {
		total += node.Weight
	}
	return &WeightedRoundRobinBalancer{
		nodes:       nodes,
		totalWeight: total,
	}
}

// Next 加权轮询选择节点
func (w *WeightedRoundRobinBalancer) Next(nodes []string) (string, error) {
	if len(w.nodes) == 0 {
		return "", errors.New("no available nodes")
	}

	// 平滑加权轮询算法
	var selected *WeightedNode
	maxWeight := 0

	for _, node := range w.nodes {
		// 当前权重加上配置权重
		node.Weight += node.Weight
		if node.Weight > maxWeight {
			maxWeight = node.Weight
			selected = node
		}
	}

	// 选中节点的当前权重减去总权重
	if selected != nil {
		selected.Weight -= w.totalWeight
		return selected.Addr, nil
	}

	return "", errors.New("no available nodes")
}

// ==================== 工厂方法 ====================

// New 根据策略名称创建对应的负载均衡器
// 参数:
//   strategy: 策略名称，支持 "round_robin"、"random"、"weighted"
// 返回:
//   LoadBalancer: 对应的负载均衡器实例
func New(strategy string) LoadBalancer {
	switch strategy {
	case "random":
		return &RandomBalancer{}
	case "weighted":
		// 加权轮询需要单独配置，这里返回默认轮询
		return &RoundRobinBalancer{}
	default:
		// 默认使用轮询
		return &RoundRobinBalancer{}
	}
}
