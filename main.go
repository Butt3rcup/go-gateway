// main.go - 网关入口文件
// 负责初始化配置、启动网关服务
package main

import (
	"flag"
	"gateway/config"
	"gateway/proxy"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "config.yaml", "配置文件路径")
	flag.Parse()

	// 加载配置文件
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	// 创建网关实例
	gw := proxy.NewGateway(cfg)

	// 优雅关闭：监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动网关（在goroutine中运行）
	go func() {
		log.Printf("网关启动，监听端口: %s", cfg.Port)
		if err := gw.Run(); err != nil {
			log.Fatalf("网关启动失败: %v", err)
		}
	}()

	// 等待退出信号
	sig := <-sigChan
	log.Printf("收到信号: %v，正在关闭网关...", sig)

	// 停止网关
	gw.Stop()
	log.Println("网关已安全关闭")
}
