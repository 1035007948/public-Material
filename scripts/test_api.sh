#!/bin/bash

echo "========================================"
echo "公益物资服务 API 测试脚本"
echo "========================================"
echo

BASE_URL="http://localhost:8080/api/v1"

echo "1. 健康检查"
curl -s http://localhost:8080/health
echo
echo

echo "2. 获取物资批次列表"
curl -s "${BASE_URL}/batches?page=1&page_size=10"
echo
echo

echo "3. 创建物资批次"
curl -s -X POST "${BASE_URL}/batches" \
  -H "Content-Type: application/json" \
  -d '{"batch_code":"BATCH-TEST-001","batch_name":"测试批次","responsible_person":"测试人员","batch_date":"2024-06-01","total_quantity":100,"remaining_quantity":100}'
echo
echo

echo "4. 获取分拣清单列表"
curl -s "${BASE_URL}/sorting-lists?page=1&page_size=10"
echo
echo

echo "5. 获取物资包列表"
curl -s "${BASE_URL}/packages?page=1&page_size=10"
echo
echo

echo "6. 获取社区配额列表"
curl -s "${BASE_URL}/quotas?page=1&page_size=10"
echo
echo

echo "7. 配额建议计算"
curl -s -X POST "${BASE_URL}/quotas/suggest" \
  -H "Content-Type: application/json" \
  -d '{"community_id":1,"batch_id":1,"demand_level":5,"available_stock":500,"historical_difference":-10,"expiry_days":60}'
echo
echo

echo "8. 分拣准确率统计"
curl -s "${BASE_URL}/statistics/accuracy?start_date=2024-01-01&end_date=2024-12-31&dimension=daily&metric_type=accuracy_rate"
echo
echo

echo "9. 签收完成率统计"
curl -s "${BASE_URL}/statistics/completion?start_date=2024-01-01&end_date=2024-12-31&dimension=batch&metric_type=completion_rate"
echo
echo

echo "10. 审计日志列表"
curl -s "${BASE_URL}/audit/logs?page=1&page_size=10"
echo
echo

echo "11. 异常事件列表"
curl -s "${BASE_URL}/audit/exceptions?page=1&page_size=10"
echo
echo

echo "12. 规则配置列表"
curl -s "${BASE_URL}/rules?page=1&page_size=10"
echo
echo

echo "========================================"
echo "测试完成"
echo "========================================"
