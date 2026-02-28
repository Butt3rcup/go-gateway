// examples/order_service.go
// 模拟订单服务，用于测试网关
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
	port := flag.String("port", "9081", "服务监听端口")
	flag.Parse()

	// 健康检查接口
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// 获取订单列表
	http.HandleFunc("/api/order/list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": []map[string]interface{}{
				{"id": "ORD001", "user_id": 1, "amount": 99.99, "status": "已支付"},
				{"id": "ORD002", "user_id": 2, "amount": 199.99, "status": "待支付"},
				{"id": "ORD003", "user_id": 1, "amount": 299.99, "status": "已完成"},
			},
			"server": fmt.Sprintf("order-service:%s", *port),
		})
	})

	// 获取订单详情
	http.HandleFunc("/api/order/detail", func(w http.ResponseWriter, r *http.Request) {
		orderID := r.URL.Query().Get("id")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": map[string]interface{}{
				"id":      orderID,
				"user_id": 1,
				"amount":  99.99,
				"status":  "已支付",
				"items": []map[string]interface{}{
					{"product_id": 1, "name": "商品A", "price": 49.99, "quantity": 1},
					{"product_id": 2, "name": "商品B", "price": 50.00, "quantity": 1},
				},
				"server": fmt.Sprintf("order-service:%s", *port),
			},
		})
	})

	// 创建订单
	http.HandleFunc("/api/order/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var order map[string]interface{}
		json.NewDecoder(r.Body).Decode(&order)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":   200,
			"msg":    "订单创建成功",
			"data":   order,
			"server": fmt.Sprintf("order-service:%s", *port),
		})
	})

	addr := ":" + *port
	log.Printf("订单服务启动，监听端口: %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
