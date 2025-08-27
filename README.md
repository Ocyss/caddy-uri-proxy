# URI Proxy - Caddy 代理模块

🌐 [English](README_EN.md) | 中文

一个简单高效的 Caddy 模块，用于实现 URI 代理转发功能。通过解析 URL 路径中的目标地址，实现透明的 HTTP/HTTPS 代理转发。

## 📖 目录

- [✨ 特性](#-特性)
- [📦 安装](#-安装)
- [🚀 快速开始](#-快速开始)
- [🛠️ 工作原理](#️-工作原理)
- [🔧 开发与测试](#-开发与测试)
- [📝 配置验证](#-配置验证)
- [🚨 注意事项](#-注意事项)


## ✨ 特性

- 🚀 **简单易用**：通过 URL 路径直接指定代理目标
- 🔒 **安全入口**：可配置入口路径，增加访问控制
- 🕵️ **隐私保护**：可选择是否转发客户端真实 IP
- ⚡ **高性能**：基于 Go 原生 HTTP 客户端，支持连接复用
- 🎯 **灵活配置**：支持自定义超时时间和 User-Agent
- 📝 **详细日志**：提供详细的请求日志和错误信息

## 📦 安装

### 使用 xcaddy 构建

```bash
xcaddy build \
    --with github.com/ocyss/caddy-uri-proxy
```

### 使用 Docker

```dockerfile
FROM caddy:builder AS builder
RUN xcaddy build \
    --with github.com/ocyss/caddy-uri-proxy

FROM caddy:latest
COPY --from=builder /usr/bin/caddy /usr/bin/caddy
```

## 🚀 快速开始

### 指令语法

```caddyfile
uri_proxy [<entrance>] {
    entrance <path>
    privacy <true|false>
    timeout <duration>
    user_agent <string>
}
```

### 配置参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `entrance` | string | 无 | 访问入口路径，用于增加安全性 |
| `privacy` | boolean | `true` | 是否启用隐私模式（不转发客户端 IP, X-Forwarded-For） |
| `timeout` | duration | `60s` | 代理请求超时时间 |
| `user_agent` | string | 无 | 自定义 User-Agent 头 |

### 基础配置

最简单的配置，允许通过路径直接代理, 可能不安全

```caddyfile
:8080 {
    uri_proxy
}
```

访问示例：
- `http://localhost:8080/https://abc.com/api?foo=bar` -> `https://abc.com/api?foo=bar`
- `http://localhost:8080/http://example.com/data` -> `http://example.com/data`

### 带入口路径的安全配置

```caddyfile
:8080 {
    uri_proxy mysecret
}
```

访问示例：
- `http://localhost:8080/mysecret/https://abc.com/ping` -> `https://abc.com/ping`
- `http://localhost:8080/https://abc.com/ping` -> 404 Not Found

### 完整配置选项

```caddyfile
:8080 {
    uri_proxy {
        entrance foo
        privacy false
        timeout 30s
    }
}
```

访问示例：
- `http://localhost:8080/foo/https://abc.com/ping` -> `https://abc.com/ping` X-Forwarded-For=clientip
- `http://localhost:8080/foo/https://abc.com/timeout` -> 502 Bad Gateway



## 🛠️ 工作原理

1. **路径解析**：提取 URL 路径中的目标地址
2. **协议检查**：确保目标地址使用 HTTP/HTTPS 协议
3. **请求转发**：创建新的 HTTP 请求并转发到目标服务器
4. **响应返回**：将目标服务器的响应原样返回给客户端

### 请求流程

```text
客户端请求 → Caddy → URI Proxy → 目标服务器
↑                    ↓
← 返回响应 ←――――――――――――
```

## 🔧 开发与测试

### 本地开发

```bash
# 使用 xcaddy 进行本地开发
xcaddy run --config Caddyfile
```

## 📝 配置验证

模块包含以下验证规则：

- ✅ 入口路径长度不超过 32 个字符
- ✅ 超时时间必须为有效的 Go duration 格式
- ✅ 隐私设置必须为布尔值

## 🚨 注意事项

1. **安全性**：建议在生产环境中使用入口路径以增加安全性
2. **性能**：模块使用连接池和 Keep-Alive 来优化性能
3. **日志**：详细的日志记录有助于问题排查和监控
4. **超时**：根据目标服务的响应时间合理设置超时值

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

## 🔗 相关链接

- [Caddy 官方文档](https://caddyserver.com/docs/)
- [xcaddy 构建工具](https://github.com/caddyserver/xcaddy)
