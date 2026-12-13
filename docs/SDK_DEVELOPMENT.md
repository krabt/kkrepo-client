# kkRepo Go SDK 开发规范

## 目标与约定

- `docs/api/*.openapi.yaml` 是接口路径、参数、请求/响应模型和成功状态码的依据。
- SDK 使用 `resty.dev/v3`，通过共享 HTTP 客户端发送请求。
- 每个 API 模块都是独立子 client，并挂载在顶层 `kkrepo.Client` 上。
- API 方法接收 `context.Context`，明确返回结果和错误，不隐藏失败。

## 目录结构

```text
kkrepo/
  client.go                  # 顶层客户端、共享配置和子 client 装配
  pkg/
    client/                  # Resty v3 传输、认证选项和通用 APIError
    <module>/                # 模块子 client 和 API 模型
      client.go
      models.go
      client_test.go
```

当前模块与顶层字段：

| 模块 | 包 | 顶层字段 | 接口契约 |
| --- | --- | --- | --- |
| Blob Stores | `pkg/blobstores` | `BlobStores` | [blob-stores](./api/blob-stores.openapi.yaml) |
| Cleanup | `pkg/cleanup` | `Cleanup` | [cleanup](./api/cleanup.openapi.yaml) |
| Docker Registry V2 / OCI | `pkg/dockerregistry` | `DockerRegistry` | [docker-registry-v2](./api/docker-registry-v2.openapi.yaml) |
| Nexus migration | `pkg/migration` | `NexusMigration` | [nexus-migration](./api/nexus-migration.openapi.yaml) |
| Repositories | `pkg/repositories` | `Repositories` | [repositories](./api/repositories.openapi.yaml) |
| Routing rules | `pkg/routingrules` | `RoutingRules` | [routing-rules](./api/routing-rules.openapi.yaml) |
| Security | `pkg/security` | `Security` | [security](./api/security.openapi.yaml) |
| Security scanning | `pkg/securityscanning` | `SecurityScanning` | [security-scanning](./api/security-scanning.openapi.yaml) |
| System management | `pkg/systemmanagement` | `SystemManagement` | [system-management](./api/system-management.openapi.yaml) |

## 各模块实现逻辑

所有模块通过顶层 `kkrepo.Client` 注入同一个共享 `pkg/client.Client`。JSON 接口统一使用 `Do` 完成请求、状态码校验和响应解码；流式或非 JSON 接口按需使用 `DoRaw`，由模块处理响应头及响应体生命周期。以下概述当前子 client 的职责，具体路径和字段仍以对应 OpenAPI 文档为准。

### Blob Stores

包：`kkrepo/pkg/blobstores`；API 前缀：`internal/blob-stores`。

- `List`、`Create`、`Update`、`Delete` 分别处理存储列表和生命周期管理；删除请求以服务端返回的成功状态为准，不在 SDK 侧模拟“存储必须为空”等业务校验。
- `Check` 调用指定存储的探测接口并返回读写检查结果；`Usage` 获取按存储 ID 索引的使用量快照。
- 配置类请求和响应由专用模型承载；删除操作只接受 OpenAPI 声明的无内容成功状态。

### Cleanup

包：`kkrepo/pkg/cleanup`；API 前缀：`internal/cleanup`。

- 先通过 `ListCapabilities` 查询各仓库格式支持的清理能力；策略的列表、创建、读取、更新和删除由独立方法处理，可选分页参数不设置时不发送。
- `PreviewSchedule` 只预览计划时间；`StartRun` 触发试运行或清理任务，随后可通过运行列表、详情、摘要和条目分页查询进度，并通过 `CancelRun` 请求取消未结束的任务。
- 清理保护规则提供列表和 CRUD。删除时必须传入调用方已知的 `updatedAt`，策略删除传入 `revision`，用于遵守服务端的并发控制约定。
- 任务启动和取消按 OpenAPI 接受异步状态码；客户端不自行轮询，调用方按需继续查询运行状态。

### Docker Registry V2 / OCI

包：`kkrepo/pkg/dockerregistry`。

- 支持 Registry V2 的版本探测、catalog、tag、manifest、blob、token、上传会话，以及 OCI referrers 查询。目录和标签使用 `n` / `last` 游标参数。
- `NewClient` / `NewConnectorClient` 面向 `/v2/{image}` 布局；`NewRepositoryClient` 将仓库名绑定到 `/v2/{repository}` 共享入口。仓库名按路径段编码并拒绝空段、`.` 和 `..`；digest、reference、上传 UUID 作为单独路径值编码。
- manifest 和 blob 下载返回流式 body，由调用方负责关闭；上传以 `io.Reader` 流式发送。上传状态、分块、完成及取消操作都支持服务端返回的 `Location`，保留其 query，并继续使用共享 client 配置的源站。
- 响应除状态外还保留 Registry/OCI 相关头信息。manifest 发布要求提供 `Content-Type`，上传完成要求提供 digest；成功状态码按具体操作校验。

### Nexus Migration

包：`kkrepo/pkg/migration`；API 前缀：`internal/migration/nexus`。

- `Preflight` 检查 Nexus 来源及迁移条件，不写入迁移数据；`Run` 执行系统元数据迁移。
- 仓库数据迁移采用异步 job 模型：创建并启动 job 后，可按 ID 查询状态或列出近期任务；metadata discovery、package/blob 同步和失败包重试通过各自的触发操作启动。
- SDK 返回服务端 job 状态，不在内部启动后台 goroutine、自动重试或隐藏轮询行为。

### Repositories

包：`kkrepo/pkg/repositories`；API 前缀：`internal/repositories`。

- 提供仓库列表、创建、读取、更新、删除，以及可上传仓库、recipe、Conan 默认值和用量快照查询。仓库名称作为单一路径参数编码。
- group 仓库通过 `ReplaceRepositoryMembers` 替换成员集合；出站代理支持单仓库配置、批量模式更新和连通性测试。
- 格式专属操作按 APT、Alpine、Conan、R 各自的状态/配置接口实现；APT 和 Alpine 支持元数据重建及签名密钥操作，Alpine 还可下载公钥，R 支持索引状态和重建。
- Alpine 公钥使用原始响应读取，返回 body 与 `Content-Type`；SDK 读取完成后关闭响应体，并将读取或关闭错误返回给调用方。

### Routing Rules

包：`kkrepo/pkg/routingrules`。

- 使用 Nexus 兼容的 routing-rules API 完成列表、创建、按名称读取、更新和删除；名称作为路径值编码。
- kkRepo 扩展接口提供规则关联仓库列表，以及在仓库相对路径上预览规则匹配结果。
- 预览只计算并返回结果，不会创建或更新规则；真正的写入仍由显式 CRUD 方法执行。

### Security

包：`kkrepo/pkg/security`。

- 包含 kkRepo 安全接口和 Nexus 兼容接口：当前用户登录会话、权限摘要、管理员初始化、密码/OIDC 登录流程及登出，与用户、角色、权限、外部角色映射、认证 realm 的管理。
- 认证配置覆盖 LDAP、OIDC 和匿名访问；内容选择器支持管理选项查询、预览及 CRUD；API key 支持当前用户或管理接口下的创建、查询、重置和删除，另提供安全审计日志查询。
- `Nexus` 前缀方法用于区分 Nexus 兼容资源操作，包括用户、角色、各类权限、realm、匿名设置、内容选择器和 API key。
- 初始化、配置变更、创建、重置和删除都会实际调用服务端；客户端只负责参数编码、请求/响应模型和状态码处理。API key 等敏感返回值不得写入日志。

### Security Scanning

包：`kkrepo/pkg/securityscanning`；API 前缀：`internal/security/scanning`。

- 查询扫描能力、概览、仓库、任务、运行、finding、finding 分组/关联制品及资产详情；列表参数涵盖筛选、排序和游标/偏移分页，未设置的可选项不发送。
- 仓库扫描配置、扫描策略及其不可变修订版本分别提供查询和变更操作；waiver 支持作用域预览、创建和删除，package waiver 可先查询影响范围再提交。
- `RescanAsset`、`RetryTask` 和 `CancelTask` 显式触发任务操作；不会由读取接口隐式启动扫描。
- `DownloadSBOM` 返回 CycloneDX JSON 文档字节；调用方可以继续保存或解析，不会由 SDK 写入本地文件。

### System Management

包：`kkrepo/pkg/systemmanagement`。

- `GetInternalStatus` 查询服务状态；UI 设置、全局出站代理、下载卸载（download offload）设置均提供读取和替换更新操作。
- `CheckForVersionUpdate` 将当前版本编码为查询参数，返回服务端版本检查结果；它只发起检查，不自动升级服务。
- 配置更新返回服务端保存后的 view；认证、错误处理和 JSON 解码均复用共享 client。

## 添加模块

1. 阅读对应 OpenAPI 文档中的所有 `paths`、参数、请求体、响应模型和成功状态码。
2. 在 `kkrepo/pkg/<module>` 创建包，定义模块 `Client` 和 `NewClient(*client.Client)`。
3. 在模块 `models.go` 中实现请求/响应模型，JSON 字段名必须与 OpenAPI 完全一致。
4. 每个接口操作提供清晰的 Go 方法；路径和 HTTP 方法须对应 OpenAPI。分页、过滤等可选参数使用参数结构体。
5. JSON 请求使用共享客户端的 `Do`；需要处理二进制、响应头或流式 body 时使用 `DoRaw`。调用 `DoRaw` 成功后必须关闭 `response.RawResponse.Body`。
6. 在 `kkrepo/client.go` 中添加子 client 字段，并在 `NewClient` 中使用同一个共享 `client.Client` 初始化。
7. 更新相关文档和验证程序；只添加该模块直接需要的内容。

示例结构：

```go
type Client struct {
    client *client.Client
}

func NewClient(c *client.Client) *Client {
    return &Client{client: c}
}
```

## HTTP 与模型规则

- 使用相对 API 路径，避免在服务方法中重复创建 Resty client；共享客户端负责 Basic Auth、超时和传输配置。
- 查询参数使用 `net/url.Values` 编码。显式的 `false`、`0` 和空值不得因格式化而丢失。
- 仅接受 OpenAPI 声明的成功状态码；其他状态返回共享的 `*client.APIError`，保留 HTTP 方法、URL、状态码和响应体。
- 请求和响应字段使用稳定、明确的 Go 类型及 JSON tag。可选字段使用指针或适当的可选类型，避免把“未提供”误作零值。
- 以 `time.Time` 表示明确标注为 `date-time` 的时间；大整数和十进制字符串按 schema 类型保存，避免精度损失。
- 遵循 OpenAPI 对 `writeOnly` 字段的定义；若接口明确在响应中返回 token 等敏感值，也应按契约建模，并按秘密处理，禁止写入日志或示例输出。
- 对 `oneOf`、`additionalProperties` 等开放结构，使用专用模型或 `map[string]any`，并保留服务端实际 JSON 结构。

## 认证与配置

- 通过 `kkrepo.WithBasicAuth` 配置管理员凭据；自定义 Resty 设置通过 `kkrepo.WithRestyOption`。
- 默认保持 HTTPS 证书校验；`kkrepo.WithInsecureSkipVerify` 仅用于可信开发环境，不得作为生产环境配置。该选项对 HTTP URL 不生效。
- URL、用户名和密码从环境变量或安全配置中读取，不得写入源码、测试夹具、示例或日志。集成测试可选读取 `KKREPO_INSECURE`；仅在值为 `true` 且 URL scheme 为 `https` 时跳过证书校验，默认保持校验。
- 人工联调及集成测试使用 `KKREPO_URL`、`KKREPO_ADMIN`、`KKREPO_PASSWORD`。凭据缺失时，集成测试跳过；只设置了部分变量时，测试应明确失败。
- 错误信息和成功输出不得包含认证头、密码或 API token。

## 测试与验证

- API 集成测试应调用配置的真实 kkRepo 服务，不使用 `httptest` 替代真实 API 验证。
- 默认只运行只读接口，例如列表、状态或配置查询。创建、更新、删除、迁移、重试等有副作用的接口，不得在普通集成测试中执行；除非明确配置了专用测试环境并获准执行。
- 测试至少覆盖子 client 初始化、代表性只读请求、响应反序列化和 API 错误处理。新增路径时核对请求方法、URL、参数及成功状态码。
- 修改后执行：

```sh
find . -name '*.go' -print0 | xargs -0 gofmt -w
go test ./...
go vet ./...
```

- 真实服务验证示例：

```sh
export KKREPO_URL="https://your-kkrepo-host"
export KKREPO_ADMIN="your-admin-user"
export KKREPO_PASSWORD="read-from-your-secret-store"
go test ./...
```

`go run .` 是手动只读验证入口；运行前同样应通过安全环境变量提供配置。
