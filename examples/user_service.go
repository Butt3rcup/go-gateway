// examples/user_service.go
// 模拟用户服务，用于测试网关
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
	port := flag.String("port", "8081", "服务监听端口")
	flag.Parse()

	// 健康检查接口
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// 获取用户列表
	http.HandleFunc("/api/user/list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": []map[string]interface{}{
				{"id": 1, "name": "张三", "age": 25},
				{"id": 2, "name": "李四", "age": 30},
				{"id": 3, "name": "王五", "age": 28},
			},
			"server": fmt.Sprintf("user-service:%s", *port),
		})
	})

	// 获取用户详情
	http.HandleFunc("/api/user/detail", func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("id")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 200,
			"msg":  "success",
			"data": map[string]interface{}{
				"id":     userID,
				"name":   "张三",
				"age":    25,
				"email":  "zhangsan@example.com",
				"server": fmt.Sprintf("user-service:%s", *port),
			},
		})
	})

	// 创建用户
	http.HandleFunc("/api/user/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		var user map[string]interface{}
		json.NewDecoder(r.Body).Decode(&user)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"code":   200,
			"msg":    "用户创建成功",
			"data":   user,
			"server": fmt.Sprintf("user-service:%s", *port),
		})
	})

	addr := ":" + *port
	log.Printf("用户服务启动，监听端口: %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
