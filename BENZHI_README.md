# BENZHI 评测说明：task173-protoevolve

开放协议演进兼容性证明服务（Go + SQLite）。

## 标准命令（必须在项目 env/ 目录执行）

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/protoevolve --smoke-test --db smoke.db
```

`--smoke-test` 契约：真实创建协议/版本/消息/字段/能力/端点 → 执行两条证明（不兼容 + 兼容）→ 冻结契约 → 关闭并重开同一数据库验证恢复 → 退出码 0，输出 `SMOKE-OK`。

## Docker 双架构

```bash
bash build_benzhi_docker.sh <镜像名> linux/amd64
bash build_benzhi_docker.sh <镜像名> linux/arm64
docker run --rm <镜像名> --smoke-test   # ENTRYPOINT 已指定二进制，仅传 flag
```

## HTTP 接口

统一 `/api` 前缀；完整清单见 README.md。核心闭环：

1. `POST /api/protocols` → 创建协议。
2. `POST /api/protocols/{id}/versions` → 创建版本（草拟）。
3. `POST /api/versions/{id}/messages` + `POST /api/messages/{id}/fields` → 登记消息与字段语义。
4. `POST /api/versions/{id}/validate` → 校验；`POST /api/versions/{id}/publish` → 发布。
5. `POST /api/protocols/{id}/endpoints` → 登记客户端/服务端端点声明（版本区间 + 能力）。
6. `POST /api/proofs` → 双向字段读写约束展开，返回兼容/需降级/不兼容。
7. `POST /api/contracts` + `/api/contracts/{id}/freeze` → 冻结兼容矩阵为发布契约。
