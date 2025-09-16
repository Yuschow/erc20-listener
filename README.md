# Gin 项目示例

这是一个最小的 Gin 项目样板，包含一个 `/ping` 路由用于验证服务是否正常。

假设的 module 名称（可修改）：

```
github.com/jarvis2077/go-chain-sync
```

快速开始：

1. 在项目根目录运行（如果还没初始化 `go.mod`）：

```bash
# 使用合适的 module 名称替换 github.com/jarvis2077/go-chain-sync
go mod init github.com/jarvis2077/go-chain-sync
```

2. 获取依赖并运行测试：

```bash
go get github.com/gin-gonic/gin@latest
go test ./...
```

3. 运行服务：

```bash
go run .
```

访问 http://localhost:8080/ping 应返回 `{ "message": "pong" }`。

如果你想用其他 module 名，替换 `go mod init` 的参数即可。
