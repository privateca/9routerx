# 9RouterX 快速开始（简体中文）

本指南是 [简体中文 README](./README.md) 的补充。完整文档请参阅英文 README 和 [wiki](https://yanstd888.github.io/9routerx/)。

## 环境要求

- **运行二进制：** 无需 Node.js（单个 Go 二进制）。
- **从源码构建：** Go 1.27 和 Bun 1.x（仪表板会嵌入二进制，因此先构建 web），然后 `make build`。
- **Node.js >= 18：** 仅在安装 npm 包装器时需要。

## 端口与数据库

- 默认端口：`20128`。
- SQLite 数据库：`DATA_DIR/db/data.sqlite`。
- 与 9Router / 9router-go 即插即用兼容：`providers`、OAuth 连接、组合、客户端 API 密钥和使用历史无需迁移即可沿用。

| 模式 | 默认 `DATA_DIR` |
| :--- | :--- |
| Linux / macOS | `~/.9router` |
| Windows | `%APPDATA%\9router` |
| Docker | 挂载 `~/.9router:/data` 并设置 `-e DATA_DIR=/data` |

> **警告：** 不要在同一个 SQLite 文件上同时运行 9Router 和 9RouterX。请先停止旧进程，确保只有一个二进制持有写入锁。

## 第一步

1. 安装：`npm install -g 9routerx`（或从 Releases 下载二进制）。
2. 启动：`9routerx`。
3. 打开 `http://localhost:20128`，用 `123456` 登录并修改密码。
4. 创建 API 密钥：**Settings → API Keys → Create Key**。
5. 在 **Providers** 中添加提供商连接。
6. （可选）创建 **Combo** 实现多级故障转移。

## 可快速测试的免费模型

没有付费密钥时，可直接用 `oc/big-pickle`（OpenCode Free）等免费模型测试。部分模型需要一次性 OAuth 登录（例如通过 Google 的 `antigravity/gemini-3.7-flash-medium`）。

## 故障排查

- **401 Authentication required：** 还没有网关 API 密钥 — 请在 **Settings → API Keys** 中创建。
- **网关无响应：** 确认端口 `20128` 未被其他进程占用。
- **配额耗尽：** 使用组合时，9RouterX 会自动回退到更便宜/免费的模型。
