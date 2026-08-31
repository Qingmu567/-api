# New API 本地运行说明

本工作区已基于 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 搭建本地实例。

## 当前本地实例

- 地址：http://127.0.0.1:3000
- 数据库：SQLite，文件为 `data/new-api.db`
- 缓存：内存缓存；本机未安装 Docker/Redis，因此未启用 Redis
- 运行方式：Go 原生可执行文件 `new-api-local.exe`
- 日志：`logs/new-api.stdout.log`、`logs/new-api.stderr.log`
- 管理员账号：请使用本地初始化时设置的账号

## 启动

在项目根目录执行：

```powershell
$env:PORT='3000'
$env:SQLITE_PATH='./data/new-api.db?_pragma=busy_timeout(30000)&_pragma=journal_mode(WAL)&_txlock=immediate'
$env:SESSION_SECRET='change-before-production'
$env:CRYPTO_SECRET='change-before-production'
.\new-api-local.exe
```

当前 `.env` 已保存本地运行配置，直接启动 `new-api-local.exe` 也可以读取它。

## 验证

```powershell
.\scripts\local-smoke-test.ps1 -Username '<本地管理员账号>' -Password '<本地管理员密码>'
```

该脚本会检查首页、状态接口、初始化状态、登录、用户资料、模型、令牌、日志、渠道、选项、性能、系统实例和订阅接口。

## 注意

尚未配置任何上游 AI 渠道，因此可以验证网关、管理后台、认证、数据库、令牌和管理 API；不能在没有上游密钥的情况下验证真实模型请求、流式响应、计费和各供应商适配器。部署到服务器时需要重新生成 `SESSION_SECRET` 和 `CRYPTO_SECRET`，启用 HTTPS，并设置 `SESSION_COOKIE_SECURE=true` 与可信域名。

> 不要将真实的管理员密码、API Key、数据库密码或 `.env` 文件提交到 Git 仓库。
