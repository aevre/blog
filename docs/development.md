[English](development.md) · [中文](development.zh.md)

# Local Development Environment

Tool versions are managed by the root `mise.toml`: Node `24`, pnpm `11.15.1`, Go `1.27.0`, and golangci-lint `2.15.0`. Run `mise install` first.

## Backend

From the `backend` directory, run:

```bash
go run ./cmd
```

The backend depends on the following services:

- redis
- postgres (a database named `blog` must exist)

The backend program creates the tables automatically.

## Frontend

First install dependencies in the `frontend` directory:

```bash
pnpm i --frozen-lockfile
```

From the `frontend` directory, run:

```bash
pnpm dev
```
