# gocron（Laravel Go 版）

这是 gocron 的 Laravel Go 重写版第一版。后端使用 Laravel Go，前端使用 Vue 3 + Element Plus + TypeScript + Pinia，界面布局与旧版保持一致。

## 当前已完成

- 沿用旧版 MySQL 表结构，不执行自动迁移
- 旧版 `md5(password + salt)` 密码兼容登录
- `Auth-Token` JWT 认证，4 小时有效期
- 首页统计、任务列表/详情/增删改/启停/手动运行
- 任务日志列表、停止、清空
- 节点列表/增删改/连接测试
- 项目列表/新增/编辑/节点关联
- 进程列表/增删改/启动/停止/重启/启停，`process:monitor` 30 秒巡检
- 用户列表/增删改/启停/重置密码/修改我的密码
- 系统设置、登录日志、邮件/Slack/Webhook/LDAP 配置读写
- LDAP 登录：Bind + Search + 用户密码校验，首次登录自动创建 `source=ldap` 用户
- 操作日志：非 GET 请求写入 `operate_log`，密码字段递归打码
- 动态调度命令 `cron:work`（robfig/cron + 复用 gRPC node 协议）
- 复用旧版 `gocron-node` 与 gRPC 协议，无需升级节点

## 尚未完成

- 任务通知实际发送（邮件/Slack/Webhook 配置已可读写，发送逻辑还没接）
- API 签名 `/v1` 完整对齐
- gRPC 节点 TLS 暂未接入，默认使用明文连接（与旧版默认配置一致）

## 环境

- Go 1.27+
- Node.js 22.18+ / 24.11+
- MySQL 8
- 旧版 gocron 已初始化好数据库（或导入现有数据）

## 配置

```powershell
Copy-Item .env.example .env
```

然后修改 `.env`：

```ini
# 密码里的 @ 等特殊字符需要 URL 编码
DATABASE_URL=mysql://root:admin%40123@127.0.0.1:3306/gocron
SERVER_PORT=5922
AUTH_SECRET=change-me
```

生产环境请用 `.\gocron.exe key:generate` 生成 `APP_KEY`，并替换 `AUTH_SECRET`。

## 构建

```powershell
npm install
npm run build
go build -o gocron.exe .
```

## 运行

Web/API：

```powershell
.\gocron.exe
```

调度器（单独进程）：

```powershell
.\gocron.exe cron:work
```

进程守护（单独进程，30 秒巡检并拉起 worker）：

```powershell
.\gocron.exe process:monitor
```

默认访问地址：`http://127.0.0.1:5922`

首次使用旧库的账号登录，例如旧版安装时创建的 `admin / admin123`。

## 本地测试环境（WSL Docker）

`dev/` 下提供了 OpenLDAP 和 gocron-node 的测试容器：

```bash
# 编译 Linux 版旧节点
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o laravel-go/dev/gocron-node/gocron-node ./cmd/node

# 在 laravel-go/dev 下启动
docker compose up -d --build
```

- OpenLDAP：`127.0.0.1:389`
  - Base DN：`dc=example,dc=org`
  - 管理员：`cn=admin,dc=example,dc=org` / `admin`
  - 测试用户：`testuser` / `test123`
- gocron-node：`127.0.0.1:5921`

LDAP 配置可直接在“系统管理 → 登录认证”页面填写。

## 目录

```text
bootstrap/             Laravel Go 应用装配
routes/                Web/API/Channels 路由
handlers/<resource>/   按资源拆分的 HTTP handlers，只做参数绑定和响应
actions/               领域动作，一域一文件（tasks.go、projects.go 等）
models/<model>.go      一模型一文件；表名、SQL、CRUD、关联查询只在这里
services/              启动时组装的共享依赖容器
middleware/            Auth、RequireAdmin、操作日志中间件
support/api/           旧版 JSON envelope 与请求参数辅助函数
support/auth/          JWT、密码哈希、claims context
support/ldap/          LDAP 配置与认证
support/scheduler/     动态任务调度与任务执行
support/processmonitor/进程 worker 巡检
support/rpc/           复用旧版 gRPC proto + 客户端池
commands/              cron:work、process:monitor 等命令
database/              migrations/schema/seeders/factories（兼容旧库，当前为空）
tests/                 feature 测试、架构约束测试与测试应用构建
resources/js/          Vue 3 前端源码
resources/views/       SPA 外壳
public/build/          Vite 构建产物
```

## 第三方内容

`.agents/` 开发辅助技能复制自 Laravel Go example，采用 MIT License，版权声明见 `LICENSE.md`。

## 规范对齐说明

- Handler 按资源分包，路由里使用 `task.Index`、`user.Store` 这种形式；handler 只做参数绑定、调用 action/model、返回 envelope。
- 业务逻辑在 `actions/`，使用包级函数，不建零字段 `Service{}`；多步写入的事务也在 action 中。
- Model 一模型一文件，可空字段用指针，显式 `db` tag 对应旧表字段；表名和 SQL 只允许出现在 `models/`。
- 简单单表读取可以由 handler 直接调用 model；跨表、事务、scheduler/rpc 调用走 `actions/`。
- `services/` 只做共享依赖装配；基础设施在 `support/`；HTTP 中间件在 `middleware/`。
- `bootstrap.Options` 已接入 `Migrations/Schema/Seeders/Jobs/Listeners/Schedule/Services`，并自定义错误渲染保持旧前端 `{code,message,data}` 契约。
- RPC 和调度执行显式传递 `context.Context`，不再使用 `context.Background()`。
- 测试：`go test ./...`，包含 auth、middleware、scheduler 单元测试、架构约束测试和 `/up` feature 测试；feature 测试使用内存 SQLite。
- 前端检查：`npm run check`（等价 `vue-tsc --noEmit`）。

以下是为兼容旧系统保留的有意偏离，不是遗漏：

- 继续使用旧 MySQL 表结构，不执行自动迁移。
- 密码继续 `md5(password + salt)`，登录使用 `Auth-Token` JWT。
- 前端是独立 Vue SPA，不是默认骨架的 Inertia。
- 用户任务存数据库，由 `cron:work` 动态调度，不使用代码静态 `Schedule`。
