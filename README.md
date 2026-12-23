# alice

基于 Gin + GORM 的 Go Web 服务示例项目，包含分层目录结构、JWT 鉴权、请求日志、统一响应与错误码、Swagger 文档以及 Docker 构建配置。

## 目录结构

```text
.
├── api/
│   └── docs/                     # swag 生成的 Swagger 文档
├── cmd/
│   └── system/
│       └── main.go               # 程序入口
├── config/
│   └── alice.yaml                # 默认配置文件
├── internal/
│   ├── pkg/                      # 项目内部公共组件
│   │   ├── middleware/           # Gin 中间件（鉴权、日志、跨域、RequestID 等）
│   │   ├── model/                # GORM 数据模型
│   │   ├── response/             # 统一响应封装
│   │   └── xerr/                 # 统一错误码定义
│   └── system/                   # system 应用实现
│       ├── config/               # 配置结构定义
│       ├── handler/              # HTTP 请求处理
│       ├── repo/                 # 数据访问层
│       ├── router/               # 路由注册
│       ├── service/              # 业务逻辑
│       ├── svc/                  # 依赖上下文
│       └── system.go             # 应用初始化、依赖装配与生命周期管理
├── pkg/                          # 可复用的公共组件
│   ├── api/
│   │   ├── request/              # 通用请求结构（分页等）
│   │   └── system/v1/            # 接口请求/响应契约
│   ├── auth/                     # 密码加密与 Casbin 授权
│   ├── conf/                     # 配置加载
│   ├── db/                       # 数据库连接初始化
│   ├── logger/                   # 日志初始化
│   └── token/                    # JWT 签发与解析
├── script/
│   └── build-image.sh            # 构建镜像脚本
├── .dockerignore
├── Dockerfile
├── docker-compose.yaml
├── Makefile
├── go.mod
└── go.sum
```

## 快速开始

### 本地运行

需要 Go 1.26 及以上版本。

```bash
# 下载依赖
go mod download

# 编译
make build

# 运行（默认读取 config/alice.yaml）
./bin/system -c config/alice.yaml

# 或直接运行
go run ./cmd/system -c config/alice.yaml
```

服务默认监听 `0.0.0.0:8080`。`dev` 模式下可访问 Swagger 文档：

- Swagger UI：http://127.0.0.1:8080/swagger/index.html
- 健康检查：http://127.0.0.1:8080/ping

`prod` 模式下不开放 Swagger 页面。

用户管理接口（`/api/v1/users*`）需要登录态，请求头携带 `Authorization: Bearer <token>`，并通过 Casbin 校验权限；默认给第一个注册用户（ID=1）授予 `/api/v1/*` 的全部权限，可在 `casbin_rule` 表中调整策略。

### Docker 运行

```bash
# 构建并启动
docker compose up -d --build

# 查看状态（含健康检查）
docker compose ps

# 停止并移除
docker compose down
```

## 配置项

配置文件默认为 `config/alice.yaml`，可通过 `-c / --config` 指定其他路径。

| 配置项 | 说明 | 默认值 |
| --- | --- | --- |
| `application.name` | 应用名称，用于启动 banner 与日志 | `alice` |
| `application.mode` | 运行模式：`dev` 开启 Swagger，`prod` 关闭 | `dev` |
| `application.host` | 监听地址 | `0.0.0.0` |
| `application.port` | 监听端口 | `8080` |
| `logger.level` | 日志级别：`debug`/`info`/`warn`/`error` | `info` |
| `logger.filename` | 日志文件路径，为空时输出到标准输出 | `""` |
| `logger.max_size` | 单个日志文件最大容量（MB） | `100` |
| `logger.max_backups` | 日志文件最大保留个数 | `10` |
| `logger.max_age` | 日志文件最大保留天数 | `30` |
| `logger.compress` | 是否压缩历史日志 | `false` |
| `database.driver` | 数据库驱动：`sqlite`/`mysql`/`postgres` | `sqlite` |
| `database.dsn` | 数据库连接串，sqlite 为文件路径 | `alice.db` |
| `database.max_idle_conns` | 最大空闲连接数 | `2` |
| `database.max_open_conns` | 最大打开连接数 | `10` |
| `database.conn_max_lifetime` | 连接最大生命周期（秒） | `3600` |
| `database.logger.level` | GORM 日志级别 | `info` |
| `database.logger.filename` | GORM 日志文件，为空时输出到标准输出 | `""` |
| `database.logger.max_size` | GORM 日志文件最大容量（MB） | `10` |
| `database.logger.max_backups` | GORM 日志文件最大保留个数 | `10` |
| `database.logger.max_age` | GORM 日志文件最大保留天数 | `30` |
| `database.logger.compress` | 是否压缩 GORM 历史日志 | `false` |
| `jwt.key` | JWT 签名密钥 | `xxx` |
| `jwt.timeout` | JWT 有效期（秒） | `86400` |

## Make 命令

| 命令 | 说明 |
| --- | --- |
| `make` | 等同 `make all`，编译项目 |
| `make build` | 编译到 `bin/system` |
| `make swag` | 根据 handler 注释重新生成 Swagger 文档到 `api/docs` |
| `make help` | 查看所有可用命令 |
| `make clean` | 清理 `bin/` 构建产物 |
