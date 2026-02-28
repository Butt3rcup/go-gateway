@echo off
REM Windows 启动脚本 - 用于快速启动所有服务

echo 正在启动测试服务...

REM 启动用户服务（两个实例）
echo 启动用户服务 8081...
start "user-service-8081" go run examples/user_service.go -port 8081
timeout /t 2 /nobreak >nul

echo 启动用户服务 8082...
start "user-service-8082" go run examples/user_service.go -port 8082
timeout /t 2 /nobreak >nul

REM 启动订单服务（两个实例）
echo 启动订单服务 9081...
start "order-service-9081" go run examples/order_service.go -port 9081
timeout /t 2 /nobreak >nul

echo 启动订单服务 9082...
start "order-service-9082" go run examples/order_service.go -port 9082
timeout /t 2 /nobreak >nul

REM 启动商品服务
echo 启动商品服务 7081...
start "product-service-7081" go run examples/product_service.go -port 7081
timeout /t 2 /nobreak >nul

REM 启动网关
echo 启动网关 8080...
start "gateway-8080" go run main.go -config config.yaml

echo.
echo 所有服务已启动！
echo.
echo 测试命令：
echo   curl -H "Authorization: Bearer test-token" http://localhost:8080/api/user/list
echo   curl -H "Authorization: Bearer test-token" http://localhost:8080/api/order/list
echo   curl http://localhost:8080/api/product/list
echo.
