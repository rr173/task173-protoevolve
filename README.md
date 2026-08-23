# 开放协议演进兼容性证明服务

面向开放协议维护者：登记协议版本、消息字段语义、默认值与能力开关，提交客户端/服务端端点声明后，服务按消息方向展开字段读写约束，输出「兼容 / 需降级 / 不兼容」证明；审查通过的兼容矩阵可冻结为不可变发布契约，后续修改必须派生新矩阵。

## 标准命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/protoevolve --smoke-test --db smoke.db   # 离线自检（创建数据+重启恢复）
go run ./cmd/protoevolve --addr :8080 --db protoevolve.db  # 启动服务
```

## 核心 API

| 能力 | 入口 |
| --- | --- |
| 协议登记 | `POST /api/protocols` |
| 版本生命周期 | `POST /api/protocols/{id}/versions`、`/api/versions/{id}/validate|publish|retire` |
| 消息与字段 | `POST /api/versions/{id}/messages`、`POST /api/messages/{id}/fields`、`PATCH /api/fields/{id}` |
| 能力声明 | `POST /api/versions/{id}/capabilities` |
| 端点登记 | `POST /api/protocols/{id}/endpoints` |
| 兼容证明 | `POST /api/proofs`、`GET /api/proofs/{id}/steps` |
| 契约冻结 | `POST /api/contracts`、`/api/contracts/{id}/freeze`、`/api/contracts/{id}/supersede` |
| 差异与自检 | `GET /api/diff?from=N&to=M`、`GET /api/stats`、`GET /api/health` |

## 持久化

SQLite（modernc.org/sqlite v1.52.0，纯 Go 无 CGO）：`protocols`、`protocol_versions`、`messages`、`fields`、`capabilities`、`endpoints`、`endpoint_capabilities`、`proofs`、`proof_steps`、`contracts`、`contract_entries`。`--smoke-test` 关闭并重开同一数据库验证重启恢复。
