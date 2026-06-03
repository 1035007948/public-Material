# 公益物资包分拣配额与签收追溯批量对账与审计服务

## 项目简介

本系统是一个纯后端 REST API 服务，专注于公益物资包分拣配额与签收追溯业务场景。目标用户包括公益仓库管理员、社区站点负责人、项目督导。系统围绕物资批次、分拣清单、物资包、社区配额、出库记录、签收凭证等核心实体，提供生成分拣配额、打包物资包、追踪站点签收和复核数量差异等功能。

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Echo v4
- **数据库**: SQLite
- **架构**: 分层架构（Models -> Schemas -> Repositories -> Services -> Routers）

## 核心功能模块

1. **物资批次数据模型与 CRUD API** - 物资批次的全生命周期管理
2. **分拣清单批量导入预检 API** - 导入前数据校验和预检
3. **生成分拣配额领域服务** - 根据业务规则自动生成配额
4. **打包物资包计算服务** - 物资包打包计算和统计
5. **配额超发异常判定 API** - 检测和处理配额超发
6. **分拣准确率聚合统计 API** - 多维度统计分拣准确率
7. **物资包归档与快照 API** - 物资包归档和数据快照
8. **配额建议计算 API** - 根据多因素计算配额建议
9. **审计日志和操作追踪 API** - 全操作审计追踪
10. **接口测试脚本与 HTTP 样本** - 完整的API测试样本

## 核心数据实体

- 物资批次 (MaterialBatch)
- 分拣清单 (SortingList)
- 物资包 (MaterialPackage)
- 社区配额 (CommunityQuota)
- 出库记录 (OutboundRecord)
- 签收凭证 (ReceiptVoucher)
- 差异单 (DifferenceSheet)
- 状态流转记录 (StatusTransition)
- 规则配置 (RuleConfig)
- 异常事件 (ExceptionEvent)
- 审计日志 (AuditLog)
- 统计快照 (StatisticsSnapshot)

## 领域业务规则

1. **配额建议计算**: 根据社区需求等级、可用库存、历史签收差异和物资有效期计算配额建议
2. **配额超发处理**: 当出现配额超发时，必须进入异常队列，并记录触发字段、阈值、处理人和处理时限
3. **一致性校验**: 生成分拣配额前必须校验物资批次、分拣清单和物资包之间的一致性，缺少关键字段时只允许保存草稿
4. **聚合统计**: 分拣准确率、签收完成率和配额满足率需要按日/批次/责任角色聚合，支持查看明细来源
5. **状态流转限制**: 状态流转必须限制下一步动作，驳回必须填写原因

## 快速开始

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 初始化数据库

数据库会在首次运行时自动初始化和迁移。

### 3. 导入种子数据

```bash
go run ./src/main.go --seed
```

### 4. 重置种子数据

```bash
go run ./src/main.go --reset-seed
```

### 5. 启动服务

```bash
go run ./src/main.go
```

服务将在 `http://localhost:8080` 启动。

### 6. 运行测试

```bash
go test ./tests/...
```

### 7. 使用 HTTP 样本测试

使用 VS Code REST Client 插件打开 `tests/http-examples/api.http` 文件，逐个执行请求。

或使用命令行脚本：

Windows:
```bash
scripts\test_api.bat
```

Linux/Mac:
```bash
bash scripts/test_api.sh
```

## API 端点列表

### 健康检查
- `GET /health` - 服务健康检查

### 物资批次
- `GET /api/v1/batches` - 获取物资批次列表
- `POST /api/v1/batches` - 创建物资批次
- `GET /api/v1/batches/:id` - 获取单个物资批次
- `PUT /api/v1/batches/:id` - 更新物资批次
- `DELETE /api/v1/batches/:id` - 删除物资批次
- `POST /api/v1/batches/:id/status` - 物资批次状态流转

### 分拣清单
- `GET /api/v1/sorting-lists` - 获取分拣清单列表
- `POST /api/v1/sorting-lists` - 创建分拣清单
- `GET /api/v1/sorting-lists/:id` - 获取单个分拣清单
- `DELETE /api/v1/sorting-lists/:id` - 删除分拣清单
- `POST /api/v1/sorting-lists/:id/status` - 分拣清单状态流转
- `POST /api/v1/sorting-lists/precheck` - 分拣清单导入预检

### 物资包
- `GET /api/v1/packages` - 获取物资包列表
- `POST /api/v1/packages` - 创建物资包
- `GET /api/v1/packages/:id` - 获取单个物资包
- `DELETE /api/v1/packages/:id` - 删除物资包
- `POST /api/v1/packages/:id/status` - 物资包状态流转
- `POST /api/v1/packages/calculate` - 打包物资包计算
- `POST /api/v1/packages/archive` - 物资包归档

### 社区配额
- `GET /api/v1/quotas` - 获取社区配额列表
- `POST /api/v1/quotas` - 创建社区配额
- `GET /api/v1/quotas/:id` - 获取单个社区配额
- `DELETE /api/v1/quotas/:id` - 删除社区配额
- `POST /api/v1/quotas/:id/status` - 社区配额状态流转
- `POST /api/v1/quotas/suggest` - 配额建议计算
- `POST /api/v1/quotas/check-overissue` - 配额超发判定

### 出库记录
- `GET /api/v1/outbounds` - 获取出库记录列表
- `POST /api/v1/outbounds` - 创建出库记录
- `GET /api/v1/outbounds/:id` - 获取单个出库记录
- `DELETE /api/v1/outbounds/:id` - 删除出库记录
- `POST /api/v1/outbounds/:id/status` - 出库记录状态流转

### 签收凭证
- `GET /api/v1/vouchers` - 获取签收凭证列表
- `POST /api/v1/vouchers` - 创建签收凭证
- `GET /api/v1/vouchers/:id` - 获取单个签收凭证
- `DELETE /api/v1/vouchers/:id` - 删除签收凭证
- `POST /api/v1/vouchers/:id/status` - 签收凭证状态流转

### 差异单
- `GET /api/v1/differences` - 获取差异单列表
- `POST /api/v1/differences` - 创建差异单
- `GET /api/v1/differences/:id` - 获取单个差异单
- `DELETE /api/v1/differences/:id` - 删除差异单
- `POST /api/v1/differences/:id/handle` - 处理差异单

### 统计聚合
- `GET /api/v1/statistics/accuracy` - 分拣准确率统计
- `GET /api/v1/statistics/completion` - 签收完成率统计
- `GET /api/v1/statistics/satisfaction` - 配额满足率统计

### 审计日志
- `GET /api/v1/audit/logs` - 获取审计日志列表
- `GET /api/v1/audit/exceptions` - 获取异常事件列表
- `POST /api/v1/audit/exceptions` - 创建异常事件
- `POST /api/v1/audit/exceptions/:id/handle` - 处理异常事件

### 规则配置
- `GET /api/v1/rules` - 获取规则配置列表
- `POST /api/v1/rules` - 创建规则配置
- `GET /api/v1/rules/:id` - 获取单个规则配置
- `PUT /api/v1/rules/:id` - 更新规则配置
- `DELETE /api/v1/rules/:id` - 删除规则配置

### 业务领域计算
- `POST /api/v1/business/generate-quotas` - 生成分拣配额
- `POST /api/v1/business/validate-consistency` - 校验一致性
- `POST /api/v1/business/batch-import` - 批量导入

## 状态流转说明

### 物资批次状态
- `draft` (草稿) -> `pending_review` (待审核) -> `confirmed` (已确认) -> `archived` (已归档)
- `pending_review` -> `rejected` (已驳回) -> `draft`

### 分拣清单状态
- `draft` -> `pending_review` -> `confirmed` -> `archived`
- `pending_review` -> `pending_supplement` (待补充) -> `pending_review`
- `pending_review` -> `rejected` -> `draft`

### 物资包状态
- `draft` -> `pending_review` -> `packed` (已打包) -> `shipped` (已发货) -> `received` (已签收) -> `archived`
- `pending_review` -> `rejected` -> `draft`

### 社区配额状态
- `draft` -> `pending_review` -> `allocated` (已分配) -> `completed` (已完成) -> `archived`
- `pending_review` -> `rejected` -> `draft`
