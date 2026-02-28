// Package health 健康检查模块
// 定期探测后端节点健康状态，自动摘除故障节点
package health

import (
	"log"
	"net/http"
	"sync"
	"time"
)

// Status 节点健康状态
type Status int

const (
	StatusHealthy   Status = iota // 健康
	StatusUnhealthy                // 不健康
)

// NodeStatus 节点状态信息
type NodeStatus struct {
	Addr         string    // 节点地址
	Status       Status    // 健康状态
	FailCount    int       // 连续失败次数
	LastCheckAt  time.Time // 上次检查时间
}

// Checker 健康检查器
type Checker struct {
	nodes       map[string]*NodeStatus // 节点状态映射表
	mu          sync.RWMutex           // 读写锁，保护并发访问
	interval    time.Duration          // 检查间隔
	timeout     time.Duration          // 超时时间
	maxFails    int                    // 最大失败次数，超过则标记为不健康
	healthPath  string                 // 健康检查路径，如 "/health"
	stopChan    chan struct{}          // 停止信号
}

// NewChecker 创建健康检查器
// 参数:
//   interval: 检查间隔，如 10*time.Second
//   timeout: 超时时间，如 3*time.Second
//   maxFails: 最大失败次数，如 3
//   healthPath: 健康检查路径，如 "/health"
func NewChecker(interval, timeout time.Duration, maxFails int, healthPath string) *Checker {
	return &Checker{
		nodes:      make(map[string]*NodeStatus),
		interval:   interval,
		timeout:    timeout,
		maxFails:   maxFails,
		healthPath: healthPath,
		stopChan:   make(chan struct{}),
	}
}

// AddNode 添加需要监控的节点
func (c *Checker) AddNode(addr string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.nodes[addr]; !exists {
		c.nodes[addr] = &NodeStatus{
			Addr:        addr,
			Status:      StatusHealthy, // 初始状态为健康
			FailCount:   0,
			LastCheckAt: time.Now(),
		}
	}
}

// RemoveNode 移除节点
func (c *Checker) RemoveNode(addr string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.nodes, addr)
}

// IsHealthy 检查节点是否健康
func (c *Checker) IsHealthy(addr string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if node, exists := c.nodes[addr]; exists {
		return node.Status == StatusHealthy
	}
	// 未监控的节点默认为健康
	return true
}

// GetHealthyNodes 获取所有健康节点
// 参数:
//   nodes: 原始节点列表
// 返回:
//   []string: 过滤后的健康节点列表
func (c *Checker) GetHealthyNodes(nodes []string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	healthy := make([]string, 0, len(nodes))
	for _, addr := range nodes {
		if node, exists := c.nodes[addr]; exists {
			if node.Status == StatusHealthy {
				healthy = append(healthy, addr)
			}
		} else {
			// 未监控的节点默认健康
			healthy = append(healthy, addr)
		}
	}
	return healthy
}

// Start 启动健康检查（后台定时任务）
func (c *Checker) Start() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	log.Printf("健康检查器启动，间隔: %v", c.interval)

	for {
		select {
		case <-ticker.C:
			c.checkAll()
		case <-c.stopChan:
			log.Println("健康检查器停止")
			return
		}
	}
}

// Stop 停止健康检查
func (c *Checker) Stop() {
	close(c.stopChan)
}

// checkAll 检查所有节点
func (c *Checker) checkAll() {
	c.mu.RLock()
	nodes := make([]*NodeStatus, 0, len(c.nodes))
	for _, node := range c.nodes {
		nodes = append(nodes, node)
	}
	c.mu.RUnlock()

	// 并发检查所有节点
	var wg sync.WaitGroup
	for _, node := range nodes {
		wg.Add(1)
		go func(n *NodeStatus) {
			defer wg.Done()
			c.checkNode(n)
		}(node)
	}
	wg.Wait()
}

// checkNode 检查单个节点
// 原理：
//   1. 发送HTTP GET请求到节点的健康检查路径
//   2. 如果返回200状态码，认为健康
//   3. 如果失败，增加失败计数
//   4. 连续失败超过maxFails次，标记为不健康
//   5. 不健康节点恢复后，重新标记为健康
func (c *Checker) checkNode(node *NodeStatus) {
	// 构建健康检查URL
	url := "http://" + node.Addr + c.healthPath

	// 创建HTTP客户端，设置超时
	client := &http.Client{
		Timeout: c.timeout,
	}

	// 发送GET请求
	resp, err := client.Get(url)

	c.mu.Lock()
	defer c.mu.Unlock()

	node.LastCheckAt = time.Now()

	if err != nil || resp.StatusCode != http.StatusOK {
		// 检查失败
		node.FailCount++
		log.Printf("节点 %s 健康检查失败 (失败次数: %d/%d): %v",
			node.Addr, node.FailCount, c.maxFails, err)

		// 连续失败超过阈值，标记为不健康
		if node.FailCount >= c.maxFails && node.Status == StatusHealthy {
			node.Status = StatusUnhealthy
			log.Printf("节点 %s 已标记为不健康", node.Addr)
		}
	} else {
		// 检查成功
		if resp.Body != nil {
			resp.Body.Close()
		}

		// 如果之前是不健康状态，恢复为健康
		if node.Status == StatusUnhealthy {
			log.Printf("节点 %s 已恢复健康", node.Addr)
		}
		node.Status = StatusHealthy
		node.FailCount = 0
	}
}

// GetAllStatus 获取所有节点状态（用于监控）
func (c *Checker) GetAllStatus() map[string]*NodeStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]*NodeStatus)
	for addr, status := range c.nodes {
		result[addr] = &NodeStatus{
			Addr:        status.Addr,
			Status:      status.Status,
			FailCount:   status.FailCount,
			LastCheckAt: status.LastCheckAt,
		}
	}
	return result
}
