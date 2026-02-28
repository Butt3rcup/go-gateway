// Package config 配置管理模块
// 负责加载和解析网关的配置文件（YAML格式）
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 网关全局配置结构
type Config struct {
	Port     string    `yaml:"port"`     // 网关监听端口，如 "8080"
	Services []Service `yaml:"services"` // 上游服务列表
}

// Service 单个上游服务的配置
type Service struct {
	Name         string   `yaml:"name"`          // 服务名称，如 "user-service"
	Prefix       string   `yaml:"prefix"`        // 路由前缀，如 "/api/user"
	Nodes        []string `yaml:"nodes"`         // 后端节点列表，如 ["127.0.0.1:8081", "127.0.0.1:8082"]
	LBStrategy   string   `yaml:"lb_strategy"`   // 负载均衡策略: round_robin(轮询) / random(随机) / weighted(加权)
	RateLimit    int      `yaml:"rate_limit"`    // QPS限流，0表示不限流
	AuthRequired bool     `yaml:"auth_required"` // 是否需要鉴权
	HealthCheck  bool     `yaml:"health_check"`  // 是否启用健康检查
	CircuitBreak bool     `yaml:"circuit_break"` // 是否启用熔断器
}

// Load 从指定路径加载配置文件
// 参数:
//   path: 配置文件路径，如 "config.yaml"
// 返回:
//   *Config: 解析后的配置对象
//   error: 加载或解析失败时返回错误
func Load(path string) (*Config, error) {
	// 读取配置文件内容
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// 解析YAML格式到Config结构体
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
