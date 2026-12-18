[English](development.md) · [中文](development.zh.md)

# 本地开发环境

工具版本由根目录 `mise.toml` 管理：Node `24`、pnpm `11.15.1`、Go `1.27.0`、golangci-lint `2.15.0`。先运行 `mise install` 安装。

## 后端

在 `backend` 目录运行：

```bash
go run ./cmd
```

后端依赖以下服务：

- redis
- postgres（需存在名为 `blog` 的数据库）

后端程序会自动建表。

## 前端

先在 `frontend` 目录安装依赖：

```bash
pnpm i --frozen-lockfile
```

在 `frontend` 目录运行：

```bash
pnpm dev
```
