# 博客程序的表结构体

## 文章表
```sql
CREATE TABLE `article`
(
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `category_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '分类ID，分类表的主键ID',
    `author`     VARCHAR(64)  NOT NULL COMMENT '作者',
    `user_id`    BIGINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '作者用户ID',
    `created_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `title`      VARCHAR(255) NOT NULL COMMENT '标题',
    `content`    LONGTEXT     NOT NULL COMMENT '内容',
    `status`     TINYINT      NOT NULL DEFAULT 1 COMMENT '0草稿 1已发布',
    `view_count` INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '浏览次数',
    `like_count` INT UNSIGNED    NOT NULL DEFAULT 0      COMMENT '点赞数',
    PRIMARY KEY (`id`),
    KEY `idx_category_id` (`category_id`),
    KEY `idx_status` (`status`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='文章表';
```

## 分类表
```sql
CREATE TABLE `category`
(
    `id`        BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name`      VARCHAR(64)     NOT NULL COMMENT '分类名字',
    `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父分类ID，0 表示顶级分类',
    PRIMARY KEY (`id`),
    KEY `idx_parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='分类表';
```

## 标签表
```sql
CREATE TABLE `tag`
(
    `id`   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name` VARCHAR(64)     NOT NULL COMMENT '标签名字',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='标签表';
```

## 配置表
```sql
CREATE TABLE `config`
(
    `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `name`       VARCHAR(128)    NOT NULL COMMENT '配置名字',
    `value`      TEXT            NOT NULL COMMENT '配置值',
    `group_name` VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '所属分组',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`),
    KEY `idx_group_name` (`group_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='配置表';
```

## 文章标签关系表
```sql
CREATE TABLE `article_tag`
(
    `article_id` BIGINT UNSIGNED NOT NULL COMMENT '文章ID',
    `tag_id`     BIGINT UNSIGNED NOT NULL COMMENT '标签ID',
    PRIMARY KEY (`article_id`, `tag_id`),
    KEY `idx_tag_id` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='文章标签关系表';
```

## 文章点赞表
```sql
CREATE TABLE `article_like`
(
    `article_id` BIGINT UNSIGNED NOT NULL COMMENT '文章ID',
    `user_id`    BIGINT UNSIGNED NOT NULL COMMENT '点赞用户ID',
    `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '点赞时间',
    PRIMARY KEY (`article_id`, `user_id`),
    KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='文章点赞表';
```

> 聊天室相关表（`chat_messages`、`chat_user_states`、`chat_reports`、`chat_audit_logs`、`chat_moderation_logs`、`chat_settings`）以及 `comment`、`article_like`、`ai_review_log`、`user_profile` 由服务启动时 `AutoMigrate` 自动创建/补列；`user`、`article`、`category`、`tag`、`config`、`article_tag` 为核心基础表，新环境需先按本文档建表。

# 用户数据表
```sql
CREATE TABLE `user`
(
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID，注册时自动生成十位数字账号',
    `nickname`      VARCHAR(64)     NOT NULL COMMENT '用户昵称（展示昵称，允许重名）',
    `email`         VARCHAR(128)    NOT NULL COMMENT '绑定邮箱（登录账号，唯一）',
    `password_hash` VARCHAR(255)    NOT NULL COMMENT 'bcrypt 哈希，禁止存明文',
    `role`          TINYINT         NOT NULL DEFAULT 0 COMMENT '0 读者 1 管理员',
    `created_at`    DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_email` (`email`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT ='用户表';
```

> 新用户注册时由后端随机生成 10 位数字 ID（1000000000~9999999999）作为主键，登录统一使用「邮箱 + 密码 + 图形验证码」。
> 昵称只作展示，允许重名，账号之间以 ID 区分；邮箱唯一且必填，注册时需先通过图形验证码人机校验，再发送邮箱验证码证明邮箱属于本人（2 分钟内有效）。
> 角色为读者（role=0）登录后留在前台展示登录信息，角色为管理员（role=1）登录后直接跳转进入后台管理。

# 用户个人信息表
```sql
CREATE TABLE `user_profile`
(
    `user_id`         BIGINT UNSIGNED NOT NULL COMMENT '用户ID，对应用户表主键',
    `avatar`          VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '头像地址',
    `signature`       VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '个性签名',
    `address`         VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '现居地址',
    `github`          VARCHAR(128)    NOT NULL DEFAULT '' COMMENT 'GitHub 账号或主页',
    `education`       TEXT COMMENT '毕业院校与求学经历',
    `work_experience` TEXT COMMENT '工作经历与就业情况',
    `social_accounts` TEXT COMMENT '社交账号列表(JSON)',
    `tech_fields`     TEXT COMMENT '技术领域列表(JSON)',
    `hobbies`         TEXT COMMENT '兴趣爱好列表(JSON)',
    `pinned_articles` TEXT COMMENT '置顶文章ID列表(JSON)',
    `updated_at`      DATETIME(3) DEFAULT NULL,
    PRIMARY KEY (`user_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT ='用户个人信息表';
```

# 文章评论表
```sql
CREATE TABLE `comment`
(
    `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `article_id`     BIGINT UNSIGNED NOT NULL COMMENT '文章ID',
    `user_id`        BIGINT UNSIGNED NOT NULL COMMENT '评论用户ID',
    `content`        VARCHAR(500)    NOT NULL COMMENT '评论内容',
    `status`         TINYINT         NOT NULL DEFAULT 0 COMMENT '评论状态：0待审 1已发布 2已驳回',
    `ai_status`      TINYINT         NOT NULL DEFAULT 0 COMMENT 'AI审阅状态：0待审阅 1已审阅 2审阅存疑 3审阅失败',
    `ai_reason`      VARCHAR(500)    NOT NULL DEFAULT '' COMMENT 'AI审阅驳回理由或者是存疑理由或者失败原因',
    `ai_reviewed_at` DATETIME        DEFAULT NULL COMMENT 'AI审阅完成时间',
    `created_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_article_id` (`article_id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_status` (`status`),
    KEY `idx_ai_status` (`ai_status`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT ='文章评论表';
```

> AI 审核流程：查询 `status = 0 AND ai_status = 0` 的待审评论，审阅后更新 `ai_status`：
> 通过时 `ai_status = 1` 且 `status = 1`；驳回时 `ai_status = 1` 且 `status = 2` 并写入驳回理由；
> 存疑时 `ai_status = 2`、`status` 保持 0 并写入存疑理由；失败时 `ai_status = 3`、`status` 保持 0 并写入失败原因。

# AI 评论审阅日志表
```sql
CREATE TABLE `ai_review_log`
(
    `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `comment_id`        BIGINT UNSIGNED NOT NULL COMMENT '评论ID',
    `model`             VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '审阅模型',
    `success`           TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否成功',
    `latency_ms`        INT             NOT NULL DEFAULT 0 COMMENT '调用耗时(毫秒)',
    `prompt_tokens`     INT             NOT NULL DEFAULT 0 COMMENT '输入token数',
    `completion_tokens` INT             NOT NULL DEFAULT 0 COMMENT '输出token数',
    `error`             VARCHAR(500)    NOT NULL DEFAULT '' COMMENT '失败原因',
    `created_at`        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_comment_id` (`comment_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci COMMENT ='AI 评论审阅日志表';
```

> AI 审阅与文章写作助手的默认配置由服务启动时自动写入 `config` 表 `ai_review` 分组（含 `ai.review_prompt`、`ai.article_complete_prompt`、`ai.article_polish_prompt`）；`DEEPSEEK_API_KEY` 只放 `server/.env`，留空时自动使用本地 Mock 审阅器。
> 站点基础配置由服务启动时自动写入 `config` 表 `site` 分组：`site.title`（站点标题）、`site.subtitle`（副标题）、`site.report_email`（前台举报邮箱）；`ai.` 与 `site.` 前缀为内置配置，后台只允许修改值，不允许改名或删除。

## 测试数据
```sql
-- 分类：1-3 为顶级分类，4-10 为子分类
INSERT INTO `category` (`id`, `name`, `parent_id`) VALUES
(1, '技术', 0),
(2, '生活', 0),
(3, '学习', 0),
(4, '后端开发', 1),
(5, '前端开发', 1),
(6, '数据库', 1),
(7, '日常记录', 2),
(8, '随笔', 2),
(9, '学习笔记', 3),
(10, '求职面试', 3);

-- 标签
INSERT INTO `tag` (`id`, `name`) VALUES
(1, 'Go'),
(2, 'MySQL'),
(3, 'Gin'),
(4, 'Docker'),
(5, 'Redis'),
(6, '并发'),
(7, '面试'),
(8, '算法'),
(9, 'Linux'),
(10, 'Git'),
(11, '读书'),
(12, '生活');

-- 文章 20 篇（category_id：4 后端开发、6 数据库、9 学习笔记、10 求职面试）
INSERT INTO `article` (`id`, `category_id`, `author`, `title`, `content`, `view_count`) VALUES
(1, 4, '郭晓娜', 'Go 入门：环境搭建', '记录 Go 安装和第一个 Hello World。', 120),
(2, 4, '郭晓娜', 'Go 变量与基本类型', '整理 var、:= 和常用基本类型。', 98),
(3, 4, '郭晓娜', '数组与切片', '切片头和底层数组的关系。', 210),
(4, 4, '郭晓娜', 'map 的增删改查', 'map 的声明、遍历与删除。', 156),
(5, 4, '郭晓娜', '函数与多返回值', '函数定义、多返回值和错误处理。', 88),
(6, 4, '郭晓娜', '结构体与方法', '结构体定义、方法和接收者。', 134),
(7, 4, '郭晓娜', '接口与空接口', '接口定义和多态的基本用法。', 76),
(8, 4, '郭晓娜', 'goroutine 入门', 'go 关键字和 WaitGroup 的使用。', 245),
(9, 4, '郭晓娜', 'channel 通信', '无缓冲与有缓冲 channel 的区别。', 301),
(10, 6, '小娜', 'MySQL 建表规范', '字符集、主键和索引的选择。', 180),
(11, 6, '小娜', 'MySQL 索引原理', 'B+ 树索引和最左前缀原则。', 420),
(12, 4, '小娜', 'Gin 路由入门', 'GET/POST 路由与参数绑定。', 356),
(13, 4, '小娜', 'Gin 中间件', '中间件链和统一响应封装。', 267),
(14, 6, '小娜', 'Redis 缓存实践', '缓存穿透、击穿和过期策略。', 198),
(15, 6, '小娜', '用 Docker 跑 MySQL', '容器启动、端口映射和数据卷。', 233),
(16, 4, 'nanav', 'Linux 常用命令', '文件、进程和网络排查命令。', 145),
(17, 9, 'nanav', 'Git 分支管理', '分支、合并与冲突处理。', 112),
(18, 10, 'nanav', '算法：二分查找', '二分查找的边界处理。', 187),
(19, 10, 'nanav', 'Go 后端面试题整理', '整理常见 Go 后端面试题。', 512),
(20, 9, 'nanav', '读书笔记：Go 语言圣经', '记录前五章的阅读要点。', 93);

-- 文章与标签关联
INSERT INTO `article_tag` (`article_id`, `tag_id`) VALUES
(1, 1), (1, 9), (1, 10),
(2, 1), (3, 1), (4, 1), (5, 1), (6, 1), (7, 1),
(8, 1), (8, 6), (9, 1), (9, 6),
(10, 2), (11, 2), (11, 7),
(12, 3), (12, 1), (13, 3), (13, 1),
(14, 5), (14, 4), (15, 4), (15, 2),
(16, 9), (17, 10), (18, 8), (18, 7),
(19, 7), (19, 1), (19, 6),
(20, 11), (20, 1);
```