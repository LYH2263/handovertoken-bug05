# 一次性移交令牌

进程内一次性移交令牌：签发、消费、租约续期、撤销与撤销监听。

## 环境

- 镜像：`benzhi.Dockerfile` 基于 `golang:1.22`（官方多架构）
- `go.mod` 语言版本：go 1.22

## 标准命令

```bash
go build ./...
go test ./... -count=1
go vet ./...
```
