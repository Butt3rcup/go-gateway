// Package circuitbreaker 熔断器模块
// 实现熔断器模式，防止故障扩散
package circuitbreaker

import (
	"errors"
	"sync"
	"time"
)

// State 熔断器状态
type State int

const (
	StateClosed   State = iota // 关闭状态：正常工作
	StateOpen                   // 打开状态：熔断，拒绝所有请求
	StateHalfOpen               // 半开状态：尝试恢复，允许部分请求
)

// CircuitBreaker 熔断器
// 原理（三态模型）：
//   1. Closed（关闭）：正常工作，统计错误率
//   2. Open（打开）：错误率超过阈值，拒绝所有请求
//   3. HalfOpen（半开）：超时后尝试恢复，允许少量请求测试
type CircuitBreaker struct {
	name          string        // 熔断器名称
	maxRequests   uint32        // 半开状态下允许的最大请求数
	interval      time.Duration // 统计时间窗口
	timeout       time.Duration // 打开状态持续时间
	failThreshold uint32        // 失败次数阈值

	mu              sync.Mutex
	state           State     // 当前状态
	failCount       uint32    // 失败计数
	successCount    uint32    // 成功计数
	requestCount    uint32    // 请求计数
	lastStateChange time.Time // 上次状态变更时间
}

// NewCircuitBreaker 创建熔断器
// 参数:
//   name: 熔断器名称
//   maxRequests: 半开状态允许的最大请求数
//   interval: 统计时间窗口
//   timeout: 打开状态持续时间
//   failThreshold: 失败次数阈值
func NewCircuitBreaker(name string, maxRequests uint32, interval, timeout time.Duration, failThreshold uint32) *CircuitBreaker {
	return &CircuitBreaker{
		name:            name,
		maxRequests:     maxRequests,
		interval:        interval,
		timeout:         timeout,
		failThreshold:   failThreshold,
		state:           StateClosed,
		lastStateChange: time.Now(),
	}
}

// Call 执行请求（带熔断保护）
// 参数:
//   fn: 实际执行的函数
// 返回:
//   error: 执行错误或熔断错误
func (cb *CircuitBreaker) Call(fn func() error) error {
	// 检查是否允许请求
	if err := cb.beforeRequest(); err != nil {
		return err
	}

	// 执行请求
	err := fn()

	// 记录结果
	cb.afterRequest(err)

	return err
}

// beforeRequest 请求前检查
func (cb *CircuitBreaker) beforeRequest() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()

	switch cb.state {
	case StateClosed:
		// 关闭状态：检查是否需要重置计数器
		if now.Sub(cb.lastStateChange) > cb.interval {
			cb.reset()
		}
		return nil

	case StateOpen:
		// 打开状态：检查是否超时，可以进入半开状态
		if now.Sub(cb.lastStateChange) > cb.timeout {
			cb.setState(StateHalfOpen)
			return nil
		}
		// 仍在打开状态，拒绝请求
		return errors.New("circuit breaker is open")

	case StateHalfOpen:
		// 半开状态：限制请求数量
		if cb.requestCount >= cb.maxRequests {
			return errors.New("circuit breaker is half-open, too many requests")
		}
		cb.requestCount++
		return nil

	default:
		return errors.New("unknown circuit breaker state")
	}
}

// afterRequest 请求后处理
func (cb *CircuitBreaker) afterRequest(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		// 请求失败
		cb.failCount++

		// 关闭状态下，检查是否需要打开熔断器
		if cb.state == StateClosed && cb.failCount >= cb.failThreshold {
			cb.setState(StateOpen)
		}

		// 半开状态下，如果失败则重新打开
		if cb.state == StateHalfOpen {
			cb.setState(StateOpen)
		}
	} else {
		// 请求成功
		cb.successCount++

		// 半开状态下，如果成功次数达到阈值，关闭熔断器
		if cb.state == StateHalfOpen && cb.successCount >= cb.maxRequests {
			cb.setState(StateClosed)
		}
	}
}

// setState 设置状态
func (cb *CircuitBreaker) setState(state State) {
	if cb.state == state {
		return
	}

	prev := cb.state
	cb.state = state
	cb.lastStateChange = time.Now()

	// 状态切换时重置计数器
	cb.reset()

	// 日志记录状态变化
	stateNames := map[State]string{
		StateClosed:   "CLOSED",
		StateOpen:     "OPEN",
		StateHalfOpen: "HALF-OPEN",
	}
	// log.Printf("熔断器 [%s] 状态变更: %s -> %s", cb.name, stateNames[prev], stateNames[state])
	_ = prev // 避免未使用变量警告
	_ = stateNames
}

// reset 重置计数器
func (cb *CircuitBreaker) reset() {
	cb.failCount = 0
	cb.successCount = 0
	cb.requestCount = 0
}

// GetState 获取当前状态
func (cb *CircuitBreaker) GetState() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// GetStats 获取统计信息
func (cb *CircuitBreaker) GetStats() map[string]interface{} {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	stateNames := map[State]string{
		StateClosed:   "CLOSED",
		StateOpen:     "OPEN",
		StateHalfOpen: "HALF-OPEN",
	}

	return map[string]interface{}{
		"name":         cb.name,
		"state":        stateNames[cb.state],
		"fail_count":   cb.failCount,
		"success_count": cb.successCount,
		"request_count": cb.requestCount,
	}
}

// ==================== 熔断器管理器 ====================

// Manager 熔断器管理器
// 管理多个服务的熔断器
type Manager struct {
	breakers map[string]*CircuitBreaker
	mu       sync.RWMutex
}

// NewManager 创建熔断器管理器
func NewManager() *Manager {
	return &Manager{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// GetOrCreate 获取或创建熔断器
func (m *Manager) GetOrCreate(name string, maxRequests uint32, interval, timeout time.Duration, failThreshold uint32) *CircuitBreaker {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cb, exists := m.breakers[name]; exists {
		return cb
	}

	cb := NewCircuitBreaker(name, maxRequests, interval, timeout, failThreshold)
	m.breakers[name] = cb
	return cb
}

// Get 获取熔断器
func (m *Manager) Get(name string) (*CircuitBreaker, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cb, exists := m.breakers[name]
	return cb, exists
}

// GetAll 获取所有熔断器
func (m *Manager) GetAll() map[string]*CircuitBreaker {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*CircuitBreaker)
	for name, cb := range m.breakers {
		result[name] = cb
	}
	return result
}
