// examples/product_service.go
// 模拟商品服务，用于测试网关
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	port := flag.String("port", "7081", "服务监听端口")
	flag.Parse()

	// 健康检查接口
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// 获取商品列表
	http.HandleFunc("/api/product/list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": []map[string]interface{}{
				{"id": 1, "name": "iPhone 15", "price": 5999, "stock": 100},
				{"id": 2, "name": "MacBook Pro", "price": 12999, "stock": 50},
				{"id": 3, "name": "AirPods Pro", "price": 1999, "stock": 200},
			},
			"server": fmt.Sprintf("product-service:%s", *port),
		})
	})

	// 获取商品详情
	http.HandleFunc("/api/product/detail", func(w http.ResponseWriter, r *http.Request) {
		productID := r.URL.Query().Get("id")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": map[string]interface{}{
				"id":          productID,
				"name":        "iPhone 15",
				"price":       5999,
				"stock":       100,
				"description": "最新款iPhone，性能强劲",
				"images":      []string{"img1.jpg", "img2.jpg"},
				"server":      fmt.Sprintf("product-service:%s", *port),
			},
		})
	})

	// 搜索商品
	http.HandleFunc("/api/product/search", func(w http.ResponseWriter, r *http.Request) {
		keyword := r.URL.Query().Get("keyword")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": map[string]interface{}{
				"keyword": keyword,
				"results": []map[string]interface{}{
					{"id": 1, "name": "iPhone 15", "price": 5999},
					{"id": 4, "name": "iPhone 14", "price": 4999},
				},
				"server": fmt.Sprintf("product-service:%s", *port),
			},
		})
	})

	addr := ":" + *port
	log.Printf("商品服务启动，监听端口: %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
