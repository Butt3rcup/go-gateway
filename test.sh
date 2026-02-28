#!/bin/bash
# 测试脚本 - 用于测试网关功能

echo "=========================================="
echo "Go 微服务网关测试"
echo "=========================================="
echo ""

# 测试用户服务
echo "1. 测试用户服务（需要鉴权）"
echo "   请求: GET /api/user/list"
curl -s -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list | jq .
echo ""

# 测试订单服务
echo "2. 测试订单服务（需要鉴权）"
echo "   请求: GET /api/order/list"
curl -s -H "Authorization: Bearer test-token" http://localhost:8080/api/order/list | jq .
echo ""

# 测试商品服务
echo "3. 测试商品服务（无需鉴权）"
echo "   请求: GET /api/product/list"
curl -s http://localhost:8080/api/product/list | jq .
echo ""

# 测试负载均衡
echo "4. 测试负载均衡（轮询策略）"
echo "   连续请求10次，观察 server 字段变化"
for i in {1..10}; do
  echo -n "   请求 $i: "
  curl -s -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list | jq -r '.server'
done
echo ""

# 测试鉴权失败
echo "5. 测试鉴权失败（无 Token）"
echo "   请求: GET /api/user/list (无 Authorization 头)"
curl -s http://localhost:8080/api/user/list
echo ""
echo ""

# 测试路由不存在
echo "6. 测试路由不存在"
echo "   请求: GET /api/notfound"
curl -s http://localhost:8080/api/notfound
echo ""
echo ""

# 测试限流（需要快速请求）
echo "7. 测试限流（快速请求150次，超过100 QPS限制）"
echo "   观察是否出现 429 Too Many Requests"
success=0
limited=0
for i in {1..150}; do
  response=$(curl -s -o /dev/null -w "%{http_code}" -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list)
  if [ "$response" == "200" ]; then
    ((success++))
  elif [ "$response" == "429" ]; then
    ((limited++))
  fi
done
echo "   成功: $success, 被限流: $limited"
echo ""

echo "=========================================="
echo "测试完成！"
echo "=========================================="
