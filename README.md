# WebAuthn Verification Service

纯Go实现的多租户Passkey/WebAuthn验证服务，提供RP配置、一次性挑战、注册与认证验证、凭据撤销、风险信号、短期会话票据和审计事件。默认使用内存适配器，PostgreSQL、票据签名器和Webhook均通过接口替换。

## 启动

`go run ./cmd/webauthnd -config configs/config.yaml`

服务默认监听`:8080`，提供`/healthz`、`/readyz`和`/metrics`。配置可由`HTTP_ADDR`、`AUTH_TOKEN`和`LOG_LEVEL`环境变量覆盖。

浏览器打开服务根路径可使用内置运维页，检查服务状态并按租户查看 WebAuthn 验证审计事件。

## 示例流程

先创建RP配置，再请求注册挑战。注册验证请求接收`challenge`、`origin`、`credential_id`和32字节Ed25519公钥的base64值；认证验证接收签名、客户端数据和认证器数据。挑战只能消费一次，凭据撤销后认证会被拒绝。

## 目录与规模

`cmd`为入口，`internal`按领域和`domain/application/adapter/infrastructure`分层，`api`存放契约，`configs`、`migrations`、`deploy`和`scripts`用于交付。非测试Go源码不少于2100行；测试文件、生成代码、迁移SQL、配置和构建产物不计入。

## 验证

运行`gofmt -w .`、`go test ./...`、`go vet ./...`和`go build ./...`。
