# 后端代码开发规范

本规范适用于 `E:\blog\server` Go 后端服务。新增或修改后端代码时必须遵循以下约定。

## 1. 总体分层

```text
server/
  main.go            程序入口：配置校验、AutoMigrate、初始化默认配置、启动 worker/核心服务、注册路由、优雅关闭
  router/            只负责路由注册，按功能域拆分文件，不写业务逻辑
  handler/<功能>/     HTTP 接口 + 该功能核心逻辑，只允许两层目录
  api/<功能>/         HTTP 请求 Req / 响应 Resp DTO，只依赖标准库
  middleware/        鉴权、角色校验、CORS、限流等横切逻辑
  dao/               数据访问：db.go、model/、query/、auth/
  config/            环境变量配置加载与校验
  helper/            通用响应封装、上传文件工具
```

- 功能目录统一为：`account`、`article`、`comment`、`profile`、`category`、`tag`、`config`、`chat`、`cyberdebate`、`ai`。
- 不再按前台/后台分目录，不允许出现 `handler/core/xxx` 这种三级结构。
- 路由层只做路径、HTTP 方法和中间件绑定；业务逻辑不能写在 `router` 中。
- `api/<功能>` 与 `handler/<功能>` 按业务域一一对应。

## 2. API DTO 规范

- 每个 JSON 接口都必须有明确的 Req/Resp 结构，定义在对应 `api/<功能>/<功能>.go`。
- `api` 包只依赖标准库（如 `time`、`mime/multipart`），禁止导入 `gin`、`dao`、`model`、`helper`。
- 命名按动作区分：
  - `XxxReq` / `XxxResp`，如 `LoginReq`、`AdminArticleListResp`
  - 前后台结果不同时用 `FrontProfileResp`、`AdminProfileResp`
  - 无参数接口使用空结构体，如 `GetCategoryListReq struct{}`
  - 路径参数用 `json:"-"` 字段表示，手动解析后写入，避免出现在请求体中
- 标签约定：
  - 请求体：`json:"..."`
  - 查询参数：`form:"..."`
  - 必填校验：`binding:"required"`
  - 字段说明：所有 Req/Resp 结构体字段必须加 `description:"中文字段含义"`，追加在已有标签末尾，禁止遗漏
  - 响应字段保持前端契约，使用 `json:"..."`；已有 `List` / `Total` 等大写字段不要随意改名
- handler 内禁止再用 `gin.H`、匿名响应结构或直接返回 `model` 数据；结构转换逻辑放在 handler 的 `mapping.go` 或辅助函数中。
- 空响应接口返回 `api.XxxResp{}`，不要返回 `nil`。
- 修改已有接口响应字段前必须确认前端已同步调整，不得破坏前端契约。

## 3. Handler 组织规范

- HTTP 处理器统一使用“结构体 + 方法”：
  - 单角色功能：`handler` + 包级变量 `Handler`，如 `account.Handler.Login`、`chat.Handler.WS`
  - 前后台共存功能：`frontHandler` / `adminHandler` + `Front` / `Admin`，如 `article.Front.Index`、`article.Admin.Create`
- 使用零值空结构体变量，不再写 `init()` 初始化单例。
- 同一接收者类型内方法名不能重复；前后台需要共用短方法名（如 `Index`、`Create`）时拆分为 `Front` 和 `Admin` 两个接收者类型。
- 方法体标准流程：
  1. 绑定 Req 参数并校验
  2. 或先解析路径参数 ID
  3. 调用 `dao` 或同包核心逻辑
  4. 转成 `api.XxxResp`
  5. 用 `helper.Success` / `helper.Error` 返回
- 处理器要尽早返回，错误提示用中文、面向用户，不暴露 SQL 或内部错误细节。
- 同功能的核心逻辑、后台 worker、映射函数都直接放在 `handler/<功能>/` 下；例如评论审阅 worker 位于 `handler/comment`。
- 非 HTTP 的通用能力（如 `handler/ai`）保留普通包级函数或 `Service` 结构，不必强行套用 HTTP handler 的 Front/Admin 模式。

## 4. 路由与中间件规范

- `router/router.go` 提供统一入口 `Register(r)`，内部统一创建 `/admin` 路由组并挂载 `AuthRequired + AdminRequired`。
- 每个功能一个路由文件：`account.go`、`article.go`、`comment.go` 等，注册函数命名为 `registerXxx`。
- 新增路由必须同时补齐：
  - `api/<功能>` 中的 Req/Resp
  - `handler/<功能>` 中的处理方法
  - `router/<功能>.go` 中的路由注册（以及 `router.go` 中对应的 `registerXxx` 调用，如为新功能）
- 路由注册必须保持 HTTP 方法、路径、中间件语义清晰，不改变已有路径。
- 鉴权信息统一从 `dao/auth` 读取：
  - `auth.Set` / `auth.Get` 读写上下文登录信息
  - `auth.ParseToken` 解析 JWT，禁止在 `middleware` 外重复实现一份解析逻辑
- 聊天室接口使用独立的 `ChatAuthRequired` / `ChatAdminRequired`，不要混用普通后台中间件。
- 普通后台管理接口使用 `AuthRequired + AdminRequired`；公开接口需要识别登录态时使用 `OptionalAuth`。
- 限流使用 `RateLimitIP` / `RateLimitUser`，通过参数配置速率和突发桶大小。

## 5. 数据访问与模型规范

- 统一使用全局 `dao.Db`；SQL 参数必须用 `?` 占位符，禁止拼接用户输入。
- 查询只取需要的字段：使用 `Select(...)`，避免把 `password_hash` 等敏感列读出。
- 多表写入必须使用事务 `dao.Db.Transaction`。
- 查不到记录用 `errors.Is(err, gorm.ErrRecordNotFound)` 判断。
- 列表返回前用 `make([]T, 0)` 初始化，保证 JSON 是 `[]` 而不是 `null`。
- `dao/model/*.gen.go`、`dao/query/*.gen.go` 由 gentool 生成，禁止手动修改；新表或新字段更新后重新生成，并在 `main.go` 的 `AutoMigrate` 中补充模型。
- 手写模型、聊天状态扩展等放在对应 `dao/model` 文件中。
- GORM 链式查询必须接收返回值（`query = query.Where(...)`），否则条件会丢失。

## 6. 安全与配置规范

- `.env` 不入库，`.env.example` 记录所有配置项；密钥、数据库密码、SMTP 密码不得写进代码。
- 启动时校验 JWT 密钥，禁止弱密钥或空密钥上线。
- 密码使用 bcrypt 哈希；登录、注册、找回密码必须带图形验证码/邮箱验证码和频率限制。
- JWT 无状态鉴权；登出、封禁、改密通过递增 `token_version` 让旧令牌立即失效。
- 聊天室和后台管理操作写入审计/审核日志；日志不记录明文密码和 token。
- 上传文件必须校验大小、扩展名和真实图片类型（`helper.DetectImageType`）；删除文件统一走 `helper.RemoveUploadFile` 防止路径穿越。
- 后台接口必须经过 `AuthRequired + AdminRequired`；聊天室管理接口必须经过 `ChatAdminRequired`。
- 公开接口不要泄漏用户敏感字段；对外结构使用 `api` DTO，不直接暴露 `model`。

## 7. 响应与错误约定

- 普通 JSON 接口统一使用 `helper/resp.go`：

  ```json
  {"code": 0, "msg": "成功提示", "data": {}}
  ```

  - `code == 0` 表示成功
  - 业务接口 HTTP 状态码通常固定为 200，前端按 `code` 判断成败
- 聊天室 REST/鉴权/SSE 等特殊接口使用真实 HTTP 状态码（401/403/429/500），错误体使用 `api/chat.ErrorResp`、`api/chat.WSErrorResp`、`api/cyberdebate.ErrorResp` 或统一 `helper.Resp`，禁止使用 `gin.H`。
- 错误提示保持统一中文文案；底层错误只写日志，不返回给前端。
- WebSocket 升级接口和 SSE 事件流属于长连接协议，不属于普通 JSON 请求/响应接口。

## 8. 命名、注释与提交流程

- Go 包名小写；`api/<功能>` 与 `handler/<功能>` 同名对应。
- 导出的类型、函数、处理器方法写中文注释，说明用途、请求示例或非显然原因；简单直观代码不堆注释。
- 所有 Go 文件必须通过 `gofmt`。
- 不要用全局 `gofmt -w .` 改写无关的 gentool 生成文件；只格式化本次修改的文件或目录。
- 修改完成后至少执行：

  ```bash
  gofmt -w <修改目录>
  go build ./...
  go test ./...
  go vet ./...
  ```

- 新增功能的标准步骤：
  1. 在 `api/<功能>` 定义 Req/Resp
  2. 在 `handler/<功能>` 添加 handler 方法和核心逻辑
  3. 在 `router/<功能>.go` 注册路由，并在 `router.go` 中引入 `registerXxx`
  4. 需要新表/新配置时更新 `dao/model`、`AutoMigrate`、默认配置初始化
  5. 添加测试并更新 readme 相关接口说明
