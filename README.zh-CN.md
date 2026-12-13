# kkRepo Go SDK

[简体中文](./README.zh-CN.md) | [English](./README.md)

kkRepo 管理 API 与 Docker Registry V2 / OCI 接口的 Go SDK。底层使用
[`resty.dev/v3`](https://pkg.go.dev/resty.dev/v3) 和共享 HTTP client；每个 API
模块都作为独立子 client 挂载在顶层 client 上。

## 环境要求

- Go 1.27.4 或更新版本
- 可访问的 kkRepo 服务，以及目标 API 所需的访问凭据

## 安装

```sh
go get github.com/krabt/kkrepo-client/kkrepo
```

## 快速开始

以下示例从环境变量读取连接信息，列出 Blob Stores，不在源码中写入凭据：

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/krabt/kkrepo-client/kkrepo"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	baseURL := os.Getenv("KKREPO_URL")
	username := os.Getenv("KKREPO_ADMIN")
	password := os.Getenv("KKREPO_PASSWORD")
	if baseURL == "" || username == "" || password == "" {
		return errors.New("KKREPO_URL, KKREPO_ADMIN, and KKREPO_PASSWORD must all be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := kkrepo.NewClient(baseURL, kkrepo.WithBasicAuth(username, password))
	stores, err := client.BlobStores.List(ctx)
	if err != nil {
		return fmt.Errorf("list blob stores: %w", err)
	}

	fmt.Printf("Found %d blob stores\n", len(stores.Stores))
	return nil
}
```

## API 模块

所有模块共用顶层 client 的配置与 HTTP transport。对应的 OpenAPI 文件描述了各
模块的接口契约。

| 模块 | 子 client | OpenAPI |
| --- | --- | --- |
| Blob Stores | `client.BlobStores` | [blob-stores](./docs/api/blob-stores.openapi.yaml) |
| Cleanup | `client.Cleanup` | [cleanup](./docs/api/cleanup.openapi.yaml) |
| Docker Registry V2 / OCI | `client.DockerRegistry` | [docker-registry-v2](./docs/api/docker-registry-v2.openapi.yaml) |
| Nexus migration | `client.NexusMigration` | [nexus-migration](./docs/api/nexus-migration.openapi.yaml) |
| Repositories | `client.Repositories` | [repositories](./docs/api/repositories.openapi.yaml) |
| Routing rules | `client.RoutingRules` | [routing-rules](./docs/api/routing-rules.openapi.yaml) |
| Security | `client.Security` | [security](./docs/api/security.openapi.yaml) |
| Security scanning | `client.SecurityScanning` | [security-scanning](./docs/api/security-scanning.openapi.yaml) |
| System management | `client.SystemManagement` | [system-management](./docs/api/system-management.openapi.yaml) |

必要时，可选请求字段使用指针区分“未提供”与显式的 `false`、`0` 或空字符串。
凭据和 API token 都属于敏感信息：部分创建操作会在响应中返回 token，应安全保存，
不要写入日志。

## HTTPS 证书校验

默认会校验 HTTPS 证书及主机名。仅在可信的本地开发环境连接自签名证书服务时，
才显式关闭校验：

```go
client := kkrepo.NewClient(
    baseURL,
    kkrepo.WithBasicAuth(username, password),
    kkrepo.WithInsecureSkipVerify(),
)
```

此选项会关闭证书链和主机名校验，使连接容易受到中间人攻击。生产环境请勿使用；
应优先配置受信任的 CA。若使用不暴露 TLS 配置的自定义 HTTP transport，请直接在
该 transport 上配置 TLS 行为。

客户端支持 HTTP 和 HTTPS。使用 HTTP BasicAuth 时，Resty 的相关警告会被抑制，但
HTTP 不会加密凭据；在不可信网络中请使用 HTTPS。

## 错误与响应体

请求方法接收 `context.Context`。非成功 HTTP 响应会作为 `*kkrepo.APIError` 返回，
其中包含请求元数据和响应体。处理错误详情时应注意敏感信息，避免记录未经清理的
响应内容。Docker Registry 中返回流式响应体的方法会将 body 所有权交给调用方；
使用完成后必须关闭。

## 验证

运行测试和静态检查：

```sh
go test ./...
go vet ./...
```

真实服务集成检查从 `KKREPO_URL`、`KKREPO_ADMIN` 和 `KKREPO_PASSWORD` 读取配置；
缺少所需配置时会跳过。`KKREPO_INSECURE` 是可选布尔值，默认关闭；仅对 HTTPS 生效，
使用普通 HTTP 时不会配置 TLS。运行手动只读验证程序：

```sh
export KKREPO_URL="https://your-kkrepo-host"
export KKREPO_ADMIN="your-admin-user"
export KKREPO_PASSWORD="<retrieve securely>"
# 仅在可信开发环境使用自签名证书时设置。
export KKREPO_INSECURE="true"
go run .
```

手动验证会列出 Blob Stores，并输出名称、类型、路径及总数。请通过安全环境变量或
secret manager 提供凭据，切勿将凭据提交到源码管理。

模块设计、实现约定和测试方式请参阅
[SDK 开发规范](./docs/SDK_DEVELOPMENT.md)。
