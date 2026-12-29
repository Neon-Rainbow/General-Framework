# General-Framework

基于 **Go + Gin** 的轻量级通用后端脚手架，聚焦于开箱即用的基础服务能力，零多余重型依赖，适合快速启动中小规模 API 服务并按需扩展。

## 内置能力

- **配置管理**（`viper` + `fsnotify`）：支持 `-config` 指定 TOML 配置文件、默认值兜底、配置合法性校验与并发安全的热更新。
- **结构化日志**（`zap`）：终端 + 本地文件双写 JSON 日志，退出时统一 `Sync` 并关闭文件句柄，防路径穿越校验。
- **常用 HTTP 中间件**：
  - `RequestID`：透传或自动生成 `X-Request-Id`。
  - `Logger`：记录耗时、状态码、请求信息；对请求体做长度限制并无损还原流，对 `Authorization` / `Cookie` 等敏感请求头自动脱敏。
  - `Recovery`：捕获 `panic` 并记录堆栈，返回统一 JSON 500 响应（兼容 `broken pipe`）。
  - `CORS`：轻量跨域与 `OPTIONS` 预检支持。
- **统一响应规范**：标准 JSON 响应结构 `{code, message, data, request_id}`，覆盖 `404` / `405` / `500` 兜底处理。
- **优雅停机**：基于 `http.Server` + `SIGINT` / `SIGTERM` 信号监听，支持配置读写超时与停机超时。

## 目录结构

```text
.
├── main.go                 # 启动入口与信号监听
├── etc/config.toml         # 默认配置文件
├── config/                 # 配置加载、校验与热更新
├── log/                    # zap 日志初始化与生命周期管理
├── logo/                   # 启动 Banner
├── middleware/             # RequestID / Logger / Recovery / CORS 中间件
├── handler/                # HTTP 处理器（内置 /ping、/healthz）
├── router/                 # 路由装配与 HTTP Server 优雅启停
├── pkg/response/           # 统一响应结构与常用错误码
├── test/test.http          # 本地接口调试文件
└── Makefile                # 常用开发命令
```

## 快速开始

```bash
# 运行服务（默认加载 etc/config.toml）
make run

# 或指定配置文件运行
go run . -config etc/config.toml

# 运行单元测试（含竞态检测）
make test

# 构建二进制到 bin/general-framework
make build
```

## 扩展业务接口

1. 在 `handler/` 下新增业务处理器文件，使用 `pkg/response` 返回统一 JSON。
2. 在 `router/router.go` 的 `api := r.Group("/api/" + cfg.Server.Version)` 中注册路由。
3. 随着业务增长，按需新增 `service/`、`model/`（或 `dao/`）目录即可。
