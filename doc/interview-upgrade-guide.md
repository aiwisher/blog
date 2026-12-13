# 博客项目面试加分改造指南

> 适用项目：`E:\blog`（Go 1.27 + Gin 1.12 + GORM 1.31 + MySQL 8 + Vue 3）
> 目标：把"能跑通的阅读端 demo"升级成"有完整闭环、有技术深度、有数据证明"的面试项目。
> 用法：先读第 0、1 节确定路线，再按第 2、3 节逐项实现，第 6 节准备讲法。

---

## 0. 先认清：面试官眼里的"创新点"是什么

面试官判断一个博客项目，看的不是功能数量，而是三件事：

1. **有没有完整闭环**：只有查询接口的项目会被默认当作"跟着教程敲的"。有登录、有写文章、有权限，才算一个产品。
2. **有没有真实痛点和技术取舍**：浏览量每次请求都 `UPDATE` 一行，就是天然的痛点；你能说清"为什么改成 Redis 缓冲、代价是什么、数据怎么保证不丢"，比堆十个 CRUD 更值钱。
3. **有没有数据**：QPS、p99、缓存命中率、DB 写次数下降多少。没有数字的优化等于没做。

一个可靠的叙事公式：

> 场景 → 问题（含量化）→ 方案对比 → 我的取舍 → 验证数据 → 反思不足

本项目当前基线：文章列表 / 详情 / 分类 / 标签 / 浏览量排行，全部只读；无用户体系；详情页 `v-html` 直接渲染数据库内容；列表存在 N+1 查询；无限流、无缓存、无可观测性。下面所有改造都围绕这个基线展开。

---

## 1. 改造路线总览

| 优先级 | 改造项 | 解决的问题 | 工作量 | 面试价值 |
|---|---|---|---|---|
| P0 | 用户表 + JWT 登录 + 管理员权限 | 没有"人"，没有闭环 | 2~3 天 | 必需 |
| P0 | 文章 CRUD + 草稿/发布状态 | 只能读不能写 | 2 天 | 必需 |
| P0 | 修 N+1、加索引、游标分页 | 真实性能问题 | 0.5 天 | 高 |
| P0 | 统一错误码、request-id 日志、context 透传 | 工程规范 | 0.5 天 | 中高 |
| P0 | 单测 + Docker Compose + CI | "能部署、能回归" | 1~2 天 | 高 |
| P1 | **高并发阅读计数**（Redis 缓冲 + 防刷 + 批量落库） | 热点行写竞争 | 1~2 天 | **极高（推荐深挖）** |
| P1 | **Redis ZSET 排行榜** | 全表排序 + 实时性 | 0.5 天 | 高（和上一条天然组合） |
| P1 | **缓存三件套**（穿透/击穿/雪崩） | 详情页读放大 | 1 天 | **极高（推荐深挖）** |
| P1 | 中文全文搜索（MySQL ngram） | `LIKE '%kw%'` 全表扫 | 1 天 | 高 |
| P1 | Redis 滑动窗口限流 | 接口裸奔 | 0.5 天 | 中高 |
| P1 | 可观测性（metrics + pprof + 慢 SQL） | 出了问题靠猜 | 1 天 | 中高 |
| P2 | 评论、点赞、归档时间线、RSS | 产品完整度 | 1~3 天 | 中 |
| P2 | 相关文章推荐（标签相似度） | 内容运营感 | 0.5 天 | 中低 |

**建议**：P0 全做；P1 里挑 **阅读计数 + 排行榜 + 缓存** 三件套深挖成一条完整故事线，其余做到"能演示 + 能讲清原理"即可。贪多嚼不烂，面试官只追问你写进简历的那两三个点。

---

## 2. P0：先把项目补成完整闭环

### 2.1 用户表 + JWT 登录

**表结构**（追加到 `doc/tables.md` 并执行）：

```sql
CREATE TABLE `user`
(
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `username`      VARCHAR(64)     NOT NULL COMMENT '用户名',
    `password_hash` VARCHAR(255)    NOT NULL COMMENT 'bcrypt 哈希，禁止存明文',
    `role`          TINYINT         NOT NULL DEFAULT 0 COMMENT '0 读者 1 管理员',
    `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT ='用户表';
```

**依赖**：

```bash
cd E:\blog\server
go get github.com/golang-jwt/jwt/v5 golang.org/x/crypto/bcrypt
```

**`.env` 增加**：

```env
JWT_SECRET=换成一串足够长的随机字符串
JWT_EXPIRE_HOURS=24
```

**关键实现**（新建 `server/service/auth.go`，风格对齐 `index.go`）：

```go
type Claims struct {
	UID  int64 `json:"uid"`
	Role int   `json:"role"`
	jwt.RegisteredClaims
}

// LoginReq 登录参数
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "参数错误")
		return
	}

	var u model.User // gentool 生成后即可用
	err := dao.Db.WithContext(c.Request.Context()).
		Where("username = ?", req.Username).First(&u).Error
	// 用户不存在和密码错误返回同一提示，避免枚举用户名
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		helper.Error(c, 1, "用户名或密码错误")
		return
	}

	claims := Claims{
		UID:  u.ID,
		Role: int(u.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(os.Getenv("JWT_SECRET")))
	helper.Success(c, gin.H{"token": token}, "登录成功")
}
```

**鉴权中间件**（新建 `server/middleware/auth.go`）：

```go
func Auth(minRole int) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		claims := &service.Claims{}
		token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		}, jwt.WithValidMethods([]string{"HS256"})) // 显式限定算法，防 alg=none 攻击
		if err != nil || !token.Valid || claims.Role < minRole {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录或无权限"})
			return
		}
		c.Set("uid", claims.UID)
		c.Next()
	}
}
```

**路由**（`main.go`）：

```go
router.POST("/login", service.Login)
admin := router.Group("/admin", middleware.Auth(1))
{
	admin.POST("/article", service.CreateArticle)
	admin.PUT("/article/:id", service.UpdateArticle)
	admin.DELETE("/article/:id", service.DeleteArticle)
}
```

**坑**：

- bcrypt 的 cost 用默认 10 即可，别用 14+，登录会明显变慢。
- 别把 `role` 放进请求体让前端传，它必须来自数据库 / token。
- token 放 `Authorization` 头，不要放 URL 参数（会进日志）。

### 2.2 文章写接口 + 状态字段

```sql
ALTER TABLE `article`
    ADD COLUMN `status` TINYINT NOT NULL DEFAULT 0 COMMENT '0 草稿 1 已发布' AFTER `content`,
    ADD COLUMN `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP AFTER `created_at`,
    ADD INDEX `idx_status_created` (`status`, `created_at`),
    ADD INDEX `idx_view_count` (`view_count` DESC, `id`);
```

- 前台所有查询（`Index`、`GetDetails`、排行榜、搜索）统一加 `status = 1` 条件。
- 写接口用 DTO + `binding:"required,max=..."` 校验，不要直接把 `model.Article` 绑到请求上（防止前端偷传 `view_count`、`id`）。
- 删除用软删除（`deleted_at`）还是硬删除，二选一并在 README 说明理由；面试被问"误删怎么办"时软删除是加分项。
- 修改后**失效详情缓存**（见 3.3），这是缓存一致性最容易翻车的点。

### 2.3 前端最小后台

- 新增 `/login`、`/admin` 路由，`router.beforeEach` 检查 token，无 token 跳登录。
- token 存 `localStorage`，`request()` 里统一带上 `Authorization` 头，401 时跳登录（`client/src/api/blog.js` 现在是纯 GET，需要扩一个 `request(path, options)`）。
- 编辑器直接用 `md-editor-v3`（Vue 3 现成组件），提交时后端存 Markdown，渲染时再转 HTML。

### 2.4 内容渲染安全（重要，见第 4 节）

开放写端后，`ArticleDetailView.vue:62` 的 `v-html="article.content"` 就是存储型 XSS 入口。必须先做清洗再谈其他功能，否则是"给面试官演示漏洞"。

### 2.5 修复 N+1 + 索引 + 游标分页

**N+1**：`server/service/index.go:84-94` 目前是循环里逐篇查标签，10 条数据就是 11 次查询。改成批量：

```go
ids := make([]int64, 0, len(aList))
for _, v := range aList {
	ids = append(ids, v.ID)
}

type tagRow struct {
	ArticleID int64
	ID        int64
	Name      string
}
var rows []tagRow
if len(ids) > 0 {
	if err := dao.Db.WithContext(c.Request.Context()).
		Table(model.TableNameArticleTag).
		Select("article_tag.article_id, tag.id, tag.name").
		Joins("LEFT JOIN tag ON tag.id = article_tag.tag_id").
		Where("article_tag.article_id IN ?", ids).
		Scan(&rows).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}
}
tagsByArticle := make(map[int64][]model.Tag, len(ids))
for _, r := range rows {
	tagsByArticle[r.ArticleID] = append(tagsByArticle[r.ArticleID], model.Tag{ID: r.ID, Name: r.Name})
}
```

**验证方式**（面试可展示）：开 GORM 日志，修之前一次列表请求有 11 条 SQL，修之后 2 条。

**深分页**：`OFFSET 100000` 会扫掉前面所有行。改成游标分页：

```sql
SELECT id, title, created_at FROM article
WHERE status = 1 AND id < ?    -- 上一页最后一条的 id
ORDER BY id DESC LIMIT 10;
```

接口签名变成 `?cursor=123&pageSize=10`，返回 `next_cursor`。首页首屏可以保留 offset 分页，滚动加载用游标，面试时讲清两者适用场景即可。

### 2.6 统一错误码 + request-id + context 透传

- 错误码集中定义（新建 `server/helper/code.go`）：`CodeOK=0`、`CodeParam=40001`、`CodeUnauthorized=40101`、`CodeNotFound=40401`、`CodeTooMany=42901`、`CodeInternal=50000`。现在各接口都用 `1`，无法区分问题。
- 中间件生成 `X-Request-ID`（`uuid.NewString()`），写入 `c.Set("request_id", id)`、响应头，格式化成 `slog` 结构化日志：

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.Info("request",
	slog.String("request_id", rid),
	slog.String("method", c.Request.Method),
	slog.String("path", c.Request.URL.Path),
	slog.Int("status", c.Writer.Status()),
	slog.Duration("cost", time.Since(start)),
)
```

- 所有数据库 / Redis 调用改成 `.WithContext(c.Request.Context())`。现在全项目都是裸调 `dao.Db`，客户端断开后 SQL 还在跑，这是很典型的"看起来小、面试官一问就露怯"的点。
- 再给数据库查询加超时：`ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)`。

---

## 3. P1：差异化亮点（挑 2~3 个深挖）

### 3.1 高并发阅读计数（最推荐）

**现状问题**：`server/service/details.go:35-37` 每次访问都 `UPDATE article SET view_count = view_count + 1`。热门文章被反复阅读时，所有请求争抢同一行的行锁，更新会串行化；同时页面上还要再 `SELECT` 一次详情。可以用 `wrk` 压 200 并发读同一篇文章，记录基线 QPS 和 p99 作为"改造前"数据。

**方案对比**（这部分就是面试的分）:

| 方案 | 优点 | 缺点 |
|---|---|---|
| 每次同步 UPDATE | 简单、强一致 | 热点行锁、写放大 |
| Redis 计数 + 定时批量落库 | 内存原子自增，DB 压力降低 2~3 个数量级 | 有秒级延迟、宕机可能丢窗口内计数 |
| 消息队列异步落库 | 削峰、可回放 | 引入 Kafka/RabbitMQ，项目和团队成本高，博客规模不必要 |

**选型**：Redis Hash 缓冲 + 30 秒定时批量 Flush + Lua 原子取走。数据解释清楚"最多丢 30 秒的浏览量"，对博客业务完全可接受，这是**业务取舍**，不是缺陷。

**key 设计**：

```text
blog:article:views:delta      Hash   field=article_id, value=待落库增量
blog:article:view:lock:{id}:{clientHash}   String (SETNX, TTL 1h)  防刷
blog:ranking:views            ZSET   member=article_id, score=浏览量
```

**新建 `server/dao/redis.go`**：

```go
var Rdb *redis.Client

func init() {
	c := config.GetRedisConfig() // 在 config 中按 GetDbConfig 的写法补 .env 键
	Rdb = redis.NewClient(&redis.Options{
		Addr:     c.Addr,     // REDIS_ADDR，如 127.0.0.1:6379
		Password: c.Password, // REDIS_PASSWORD
	})
	if err := Rdb.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}
}
```

依赖：`go get github.com/redis/go-redis/v9`。注意你本机 Redis 容器密码是 `123456`，写进 `.env`，不要硬编码。

**新建 `server/service/viewcounter.go`**：

```go
const viewsDeltaKey = "blog:article:views:delta"

var flushViewsScript = redis.NewScript(`
local data = redis.call('HGETALL', KEYS[1])
if #data == 0 then return {} end
redis.call('DEL', KEYS[1])
return data
`)

// IncrView 记录一次有效阅读：防刷锁 + Hash 自增 + 排行榜加分
func IncrView(ctx context.Context, articleID int64, ip, ua string) {
	sum := sha256.Sum256([]byte(ip + "|" + ua))
	lock := fmt.Sprintf("blog:article:view:lock:%d:%x", articleID, sum[:8])
	ok, err := dao.Rdb.SetNX(ctx, lock, 1, time.Hour).Result()
	if err != nil || !ok {
		return // 同一 IP+UA 一小时只计一次；Redis 异常时直接跳过计数，不影响读文章
	}

	id := strconv.FormatInt(articleID, 10)
	pipe := dao.Rdb.Pipeline()
	pipe.HIncrBy(ctx, viewsDeltaKey, id, 1)
	pipe.ZIncrBy(ctx, "blog:ranking:views", 1, id)
	_, _ = pipe.Exec(ctx)
}

// FlushViews 把 Redis 中的增量批量写回 MySQL。
// Lua 脚本保证 HGETALL+DEL 原子，避免取走与自增之间的计数丢失。
func FlushViews(ctx context.Context) error {
	res, err := flushViewsScript.Run(ctx, dao.Rdb, []string{viewsDeltaKey}).Result()
	if err != nil {
		return err
	}
	arr, _ := res.([]interface{})
	for i := 0; i+1 < len(arr); i += 2 {
		id, _ := strconv.ParseInt(arr[i].(string), 10, 64)
		n, _ := strconv.ParseInt(arr[i+1].(string), 10, 64)
		if n <= 0 {
			continue
		}
		err := dao.Db.WithContext(ctx).Table(model.TableNameArticle).
			Where("id = ?", id).
			UpdateColumn("view_count", gorm.Expr("view_count + ?", n)).Error
		if err != nil {
			// 写库失败就把增量加回去，下个周期重试，避免丢计数
			_ = dao.Rdb.HIncrBy(ctx, viewsDeltaKey, strconv.FormatInt(id, 10), n).Err()
		}
	}
	return nil
}
```

**启动定时任务**（`main.go` 里起 goroutine，用 context 控制退出）：

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
go func() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			// 优雅退出前把剩余增量落库，否则这段数据要等下次启动才补
			_ = service.FlushViews(context.Background())
			return
		case <-ticker.C:
			if err := service.FlushViews(ctx); err != nil {
				slog.Error("flush views failed", "err", err)
			}
		}
	}
}()
```

**详情接口改造**：

- 读文章前调用 `IncrView(...)`（异步放到 goroutine 里也行，但注意 goroutine 里不能用已结束的请求 context，要 `context.WithoutCancel(ctx)`）。
- 返回给前端的 `view_count = 数据库值 + Redis 待落库增量`，这样用户刷新能看到实时数字，避免"我点了但没变"的观感：

```go
delta, _ := dao.Rdb.HGet(ctx, viewsDeltaKey, strconv.FormatInt(a.ID, 10)).Int64()
a.ViewCount += int32(delta)
```

- 降级：Redis 挂了时 `IncrView` 静默失败，浏览功能不受影响；后台 job 可以选择直接 fallback 到原来的 SQL 自增。**主动讲"降级路径"是面试高光**。

**验证**：

```bash
# 压测工具（Windows 用 winget 装 wrk 或用 vegeta）
wrk -t4 -c200 -d30s "http://127.0.0.1:8008/get_details?articleId=1"
# 观察：改造前后 QPS / p99；MySQL 里 view_count 增长是否和 redis 增量一致
docker exec mysql mysql -uroot -p123456 -e "select id,title,view_count from blog_db.article order by id limit 5"
```

**面试追问与答案要点**：

- 为什么用 Hash 而不是每个文章一个 String key？→ 批量 Flush 一次 Lua 取全量，减少往返；单 key 也不用 SCAN。
- 停机丢数据吗？→ 最多丢一个周期（30s），且优雅退出会强制 Flush；可接受，这是业务取舍。
- 多实例部署会怎样？→ Redis 是共享的，Flush 需要加分布式锁（`SET lock NX PX`）避免两个实例重复取走；单机项目可先不加，但要能说出来。
- 防刷只靠 IP+UA 够吗？→ 不够，可叠加"登录用户按 uid 计数"、滑动窗口限频、异常流量采样上报；讲清局限性比吹成完美方案好。

### 3.2 Redis ZSET 排行榜

把 `viewsranking.go` 的 SQL 排序换成 Redis 实时榜单，同时保留 SQL 作为冷启动回源：

```go
func GetRankings(c *gin.Context) {
	ctx := c.Request.Context()
	ids := make([]string, 0, 10)
	// 取分数最高的 10 个 member
	zs, err := dao.Rdb.ZRevRange(ctx, "blog:ranking:views", 0, 9).Result()
	if err == nil && len(zs) > 0 {
		ids = zs
	}

	if len(ids) == 0 {
		// 冷启动 / Redis 丢失：从 MySQL 回源，并重建 ZSET
		var articles []model.Article
		dao.Db.WithContext(ctx).Table(model.TableNameArticle).
			Where("status = 1").
			Order("view_count DESC, id").Limit(10).Find(&articles)
		// ... 组装返回，并 ZAdd 重建榜单
		return
	}

	// 按 ZSET 的顺序批量取标题（注意用 IN 查询后在内存里按 ids 顺序重排）
	// ... 组装 Ranking 列表，rank 用索引 i+1
}
```

**加分点**：

- ZSET 的 score 用浏览量，天然支持 `ZINCRBY` 实时更新，不需要定时全表 `ORDER BY`。
- 同分排序：ZSET 只按 score 排，同分顺序不确定。可以接受（排行榜同分无害），或者 score 编码成 `view_count * 10^10 + (最大值 - 时间戳)`，用浮点/整数复合排序，面试时讲这个 trick 很加分。
- 全量重建脚本：`ZADD blog:ranking:views score member ...`，用于数据修正后刷新。

### 3.3 缓存三件套（详情页）

**缓存策略**：Cache-Aside（读时回填、写时删除），key `blog:article:detail:{id}`，TTL 10 分钟 + 随机 0~60 秒（防同一批 key 同时过期）。

```go
var detailGroup singleflight.Group // golang.org/x/sync/singleflight（已是间接依赖）

func getArticleCached(ctx context.Context, id int64) (*model.Article, error) {
	key := fmt.Sprintf("blog:article:detail:%d", id)
	if s, err := dao.Rdb.Get(ctx, key).Result(); err == nil {
		if s == "\x00" { // 空值标记，防穿透
			return nil, gorm.ErrRecordNotFound
		}
		var a model.Article
		_ = json.Unmarshal([]byte(s), &a)
		return &a, nil
	}

	// 防击穿：同一 key 只有一个请求回源
	v, err, _ := detailGroup.Do(key, func() (any, error) {
		var a model.Article
		err := dao.Db.WithContext(ctx).Table(model.TableNameArticle).
			Where("id = ? AND status = 1", id).First(&a).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = dao.Rdb.Set(ctx, key, "\x00", time.Minute).Err() // 短 TTL 空值，防穿透
			return &a, err
		}
		if err != nil {
			return nil, err
		}
		b, _ := json.Marshal(&a)
		ttl := 10*time.Minute + time.Duration(rand.Intn(60))*time.Second // 防雪崩
		_ = dao.Rdb.Set(ctx, key, b, ttl).Err()
		return &a, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*model.Article), nil
}
```

**一致性**：文章更新/删除后**先提交事务，再删缓存**；删除失败要重试（简单做法：删失败就返回错误让用户重试，或投递一个延迟删除任务）。面试被问"先删缓存还是先更库"，回答"Cache-Aside 采用先更库、后删缓存，并配合短 TTL 兜底"即可，别背"延迟双删"却说不清为什么。

**注意**：浏览量走 3.1 的 Redis 增量，不能缓存在详情 JSON 里，否则 `view_count` 会长期不更新。所以详情缓存要么剔除 `view_count` 字段返回，要么返回时用"缓存内容 + 实时增量"拼装。

### 3.4 中文全文搜索（MySQL ngram）

**为什么不用 `LIKE '%关键词%'`**：前置通配符无法走索引，全表扫描；没有相关度排序。

**建索引**（MySQL 8，中文必须用 ngram 解析器）：

```sql
ALTER TABLE `article`
    ADD FULLTEXT INDEX `ft_title_content` (`title`, `content`) WITH PARSER ngram;
```

ngram 的 `ngram_token_size` 默认是 2（启动参数，改它要重启 MySQL）。这意味着**单字查询不生效**，接口层做校验：关键词长度 < 2 时回退到 `LIKE`，或直接返回参数错误。

**查询**：

```go
kw := strings.TrimSpace(c.Query("kw"))
if utf8.RuneCountInString(kw) < 2 {
	helper.Error(c, 40001, "关键词至少 2 个字")
	return
}

type SearchItem struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	ViewCount int32   `json:"view_count"`
	Score     float64 `json:"-"`
}
var items []SearchItem
err := dao.Db.WithContext(c.Request.Context()).
	Table(model.TableNameArticle).
	Select("id, title, view_count, MATCH(title, content) AGAINST (? IN NATURAL LANGUAGE MODE) AS score", kw).
	Where("MATCH(title, content) AGAINST (? IN NATURAL LANGUAGE MODE)", kw).
	Where("status = 1").
	Order("score DESC, view_count DESC").
	Limit(20).
	Scan(&items).Error
```

**加分点**：

- 返回摘要：在 Go 里找关键词首次出现位置，截前后 60 字，前端高亮。
- 热词统计：每次搜索 `ZINCRBY blog:search:hot 1 kw`，管理后台展示热搜 Top 10。
- 讲清边界：数据量到百万级、需要分词/拼写纠错/多字段权重时，才值得上 Elasticsearch / Meilisearch；现在 MySQL ngram 够用，这是**按规模做技术选型**的体现。

### 3.5 Redis 滑动窗口限流

用 Lua 保证"清理过期 + 计数 + 写入"原子执行：

```lua
-- KEYS[1]=限流key ARGV: now(ms), windowMs, limit, member
redis.call('ZREMRANGEBYSCORE', KEYS[1], 0, tonumber(ARGV[1]) - tonumber(ARGV[2]))
if redis.call('ZCARD', KEYS[1]) >= tonumber(ARGV[3]) then
  return 0
end
redis.call('ZADD', KEYS[1], ARGV[1], ARGV[4])
redis.call('PEXPIRE', KEYS[1], ARGV[2])
return 1
```

中间件按 `IP + 路由` 限流（如写接口 20 次/分钟），超限返回 HTTP 429 + `Retry-After`。注意：**只在写接口和管理接口上默认开启**，别把读接口限死影响演示。

### 3.6 可观测性

- `gin` 指标：`github.com/prometheus/client_golang`，暴露 `/metrics`，统计 QPS、p95/p99、错误率、DB 耗时。
- pprof：仅内网 / 开发环境挂 `/debug/pprof`。
- 慢 SQL：GORM logger 配 `SlowThreshold: 200 * time.Millisecond`，只打印慢查询 + request_id，避免日志刷屏。
- 面试问"线上接口变慢怎么排查"：看 metrics（是否某路由 p99 抬头）→ 看慢 SQL / EXPLAIN → 看 Redis 命中率 → 看连接池（`SetMaxOpenConns`）→ 结合 request_id 追日志。这套链路背下来。

---

## 4. 安全清单（写进 README，面试会问）

1. **XSS**：详情页 `v-html` 直出。方案二选一：
   - 写接口保存前用 `bluemonday.UGCPolicy().Sanitize(mdHTML)` 清洗；
   - 前端渲染前清洗，或改用 Markdown 渲染 + 白名单。
   推荐后端清洗（前端绕过太容易）。
2. **SQL 注入**：GORM 参数化已覆盖大部分；注意 `Table()` / `Order()` 这种字符串拼接处必须白名单（排序字段只允许 `view_count`、`created_at` 等枚举）。
3. **密码**：bcrypt，不存明文，不返回 `password_hash`（DTO 隔离）。
4. **JWT**：固定 HS256、校验过期、secret 只放 `.env`；不要在前端存敏感信息。
5. **CORS**：现在 `Allow-Origin: *` 且允许全部方法，上线前收紧为前端域名。
6. **限流**：防止被刷浏览量、暴力登录（登录接口叠加失败次数限制）。
7. **配置**：`.env` 加入 `.gitignore`，README 提供 `.env.example`。

---

## 5. 工程化：让项目"能信"

### 5.1 Docker Compose 一键启动

```yaml
services:
  mysql:
    image: mysql:8.4
    environment:
      MYSQL_ROOT_PASSWORD: "12345678"
      MYSQL_DATABASE: blog_db
    ports: ["3306:3306"]
  redis:
    image: redis:7
    command: redis-server --requirepass 123456
    ports: ["6379:6379"]
  server:
    build: ./server
    env_file: ./server/.env
    ports: ["8008:8008"]
    depends_on: [mysql, redis]
```

### 5.2 Makefile（或 PowerShell 脚本）

```make
run:      ; cd server && go run .
vet:      ; cd server && go vet ./...
test:     ; cd server && go test ./... -count=1
build:    ; cd server && go build -o bin/blog .
```

### 5.3 测试

- 单元测试：`viewcounter` 的防刷逻辑、JWT 中间件（用 `httptest` 造请求）。
- 集成测试：真实 MySQL（或 `testcontainers-go`）跑 `Index` 的分页/N+1 批量组装。
- 至少给"核心链路"写测试：登录 → 发文章 → 列表可见 → 详情计数。面试官问"你写了多少测试"时，报用例数和覆盖的关键路径，比覆盖率数字更可信。

### 5.4 CI

GitHub Actions：`go vet` + `go test` + `go build`，前端 `npm ci && npm run build`。哪怕只有 20 行 YAML，也能说明你懂回归。

---

## 6. 面试怎么讲

### 6.1 30 秒项目介绍（改造后版本）

> 这是一个前后端分离的博客系统，Go + Gin + GORM + MySQL，前端 Vue 3。除了基础的分类、标签、文章管理，我重点做了两件事：一是把浏览量从同步 UPDATE 改成 Redis 缓冲 + 定时批量落库，压测下 DB 写次数下降约 98%，详情页 QPS 从 300 提升到 2000+；二是围绕详情页做了缓存和防护，用空值缓存、singleflight、随机 TTL 分别解决穿透、击穿、雪崩，缓存命中率稳定在 95% 以上。项目用 Docker Compose 一键启动，CI 覆盖构建和单测。

### 6.2 深挖模板（以阅读计数为例）

- **S 背景**：热门文章每次打开都更新同一行，200 并发时 `UPDATE` 排队，p99 明显拉高。
- **T 目标**：读接口不受写压力影响，浏览量最终一致即可，允许分钟级延迟。
- **A 行动**：先压测拿基线；对比三种方案；选 Redis Hash 缓冲 + Lua 原子取走 + 30s Flush；加 IP+UA 防刷；加优雅退出兜底；加 Redis 挂掉时的降级。
- **R 结果**：给数字（QPS、p99、DB 写次数、缓存命中率），并说明"可能丢 30 秒计数"的取舍。

### 6.3 高频追问速查

| 问题 | 回答要点 |
|---|---|
| 为什么不用 MQ？ | 博客规模 QPS 不高，MQ 增加运维成本和最终一致复杂度；Redis 缓冲已足够，属于按规模选型 |
| Redis 挂了浏览量怎么办？ | 降级为直接 SQL 自增或跳过计数，读文章不受影响；恢复后从 DB 校准 |
| 缓存和数据库不一致怎么办？ | 先更库后删缓存 + 短 TTL 兜底 + 删除失败重试；接受短暂不一致 |
| 怎么防刷？ | SETNX 一小时窗口 + 登录用户维度 + 限流；说明局限 |
| 排行榜同分怎么排？ | 复合 score 或接受不稳定；讲清业务影响 |
| 搜索为什么不上 ES？ | 数据量小、运维重；ngram 足够，百万级再迁移 |
| 分页用 offset 还是游标？ | 后台管理用 offset，信息流用游标，避免深分页扫描 |
| 单测怎么隔离 DB？ | 接口层用 httptest + mock/sqlmock，集成测试用真实 MySQL 容器 |
| JWT 怎么续期 / 注销？ | 短 access token + refresh token；注销靠黑名单或版本号，简单场景靠短过期 |
| 项目有什么不足？ | 主动说：单机部署、无消息队列、无分布式锁、防刷可绕过；给出下一步演进 |

---

## 7. 四周执行计划

| 周 | 任务 | 验收标准 |
|---|---|---|
| 第 1 周 | 用户表 + JWT + 文章 CRUD + 前端后台 + XSS 清洗 | 能登录、发文、改文、草稿不可见 |
| 第 2 周 | 阅读计数改造 + ZSET 排行榜 + 压测对比 | 有改造前后 QPS/p99 截图和 DB 写次数对比 |
| 第 3 周 | 详情缓存三件套 + ngram 搜索 + 限流 | 缓存命中率可观测；搜索有相关度排序 |
| 第 4 周 | request-id 日志 + metrics + Docker Compose + CI + 测试 | `docker compose up` 能跑通；CI 绿 |

---

## 8. 不建议做的事

- **拆微服务 / 上 K8s**：单人博客拆服务只会增加故障点和面试被追问的风险。
- **为了用而用 Kafka/RabbitMQ**：没有真实峰值和回放需求，说服力为负。
- **强上 Elasticsearch**：数据量撑不起，还会被问"为什么不先用 MySQL 全文索引"。
- **只加功能不做验证**：没有压测、没有指标的新功能，在面试官眼里等于没做。

---

## 9. 最终交付物 Checklist（可直接映射到简历）

- [ ] 一个能登录、发文、管理文章的后台
- [ ] 一篇压测报告：改造前后 QPS / p99 / DB 写次数 / 缓存命中率
- [ ] 一份 README：架构图、接口清单、缓存与计数设计、降级策略、启动方式
- [ ] 一套测试 + CI 配置
- [ ] 能口述三条完整的"问题 → 取舍 → 数据"故事：阅读计数、缓存一致性、搜索选型
