# URI Proxy - Caddy Proxy Module

English | 🌐 [中文](README.md)

A simple and efficient Caddy module for implementing URI proxy forwarding functionality. It provides transparent HTTP/HTTPS proxy forwarding by parsing target addresses from URL paths.

## 📖 Table of Contents

- [✨ Features](#-features)
- [📦 Installation](#-installation)
- [🚀 Quick Start](#-quick-start)
- [🛠️ How It Works](#️-how-it-works)
- [🔧 Development & Testing](#-development--testing)
- [📝 Configuration Validation](#-configuration-validation)
- [🚨 Important Notes](#-important-notes)

## ✨ Features

- 🚀 **Simple to Use**: Specify proxy targets directly through URL paths
- 🔒 **Secure Entrance**: Configurable entrance path for enhanced access control
- 🕵️ **Privacy Protection**: Optional client IP forwarding control
- ⚡ **High Performance**: Built on Go's native HTTP client with connection pooling
- 🎯 **Flexible Configuration**: Customizable timeout and User-Agent settings
- 📝 **Detailed Logging**: Comprehensive request logging and error information

## 📦 Installation

### Build with xcaddy

```bash
xcaddy build \
    --with github.com/ocyss/caddy-uri-proxy
```

### Using Docker

```dockerfile
FROM caddy:builder AS builder
RUN xcaddy build \
    --with github.com/ocyss/caddy-uri-proxy

FROM caddy:latest
COPY --from=builder /usr/bin/caddy /usr/bin/caddy
```

## 🚀 Quick Start

### Directive Syntax

```caddyfile
uri_proxy [<entrance>] {
    entrance <path>
    privacy <true|false>
    timeout <duration>
    user_agent <string>
}
```

### Configuration Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `entrance` | string | none | Access entrance path for enhanced security |
| `privacy` | boolean | `true` | Enable privacy mode (don't forward client IP, X-Forwarded-For) |
| `timeout` | duration | `60s` | Proxy request timeout |
| `user_agent` | string | none | Custom User-Agent header |

### Basic Configuration

The simplest configuration allowing direct proxy through paths (may not be secure):

```caddyfile
:8080 {
    uri_proxy
}
```

Access examples:
- `http://localhost:8080/https://abc.com/api?foo=bar` -> `https://abc.com/api?foo=bar`
- `http://localhost:8080/http://example.com/data` -> `http://example.com/data`

### Secure Configuration with Entrance Path

```caddyfile
:8080 {
    uri_proxy mysecret
}
```

Access examples:
- `http://localhost:8080/mysecret/https://abc.com/ping` -> `https://abc.com/ping`
- `http://localhost:8080/https://abc.com/ping` -> 404 Not Found

### Complete Configuration Options

```caddyfile
:8080 {
    uri_proxy {
        entrance foo
        privacy false
        timeout 30s
    }
}
```

Access examples:
- `http://localhost:8080/foo/https://abc.com/ping` -> `https://abc.com/ping` X-Forwarded-For=clientip
- `http://localhost:8080/foo/https://abc.com/timeout` -> 502 Bad Gateway



## 🛠️ How It Works

1. **Path Parsing**: Extract target address from URL path
2. **Protocol Check**: Ensure target address uses HTTP/HTTPS protocol
3. **Request Forwarding**: Create new HTTP request and forward to target server
4. **Response Return**: Return target server's response as-is to client

### Request Flow

```
Client Request → Caddy → URI Proxy → Target Server
↑                           ↓
← Return Response ←――――――――――――
```

## 🔧 Development & Testing

### Run Tests

```bash
go test -v ./...
```

### Build Module

```bash
go build
```

### Local Development

```bash
# Use xcaddy for local development
xcaddy run --config Caddyfile
```

## 📝 Configuration Validation

The module includes the following validation rules:

- ✅ Entrance path length must not exceed 32 characters
- ✅ Timeout must be a valid Go duration format
- ✅ Privacy setting must be a boolean value

## 🚨 Important Notes

1. **Security**: Recommended to use entrance paths in production for enhanced security
2. **Performance**: Module uses connection pooling and Keep-Alive for optimization
3. **Logging**: Detailed logging helps with troubleshooting and monitoring
4. **Timeout**: Set reasonable timeout values based on target service response times

## 🤝 Contributing

Issues and Pull Requests are welcome!

## 📄 License

MIT License

## 🔗 Related Links

- [Caddy Official Documentation](https://caddyserver.com/docs/)
- [xcaddy Build Tool](https://github.com/caddyserver/xcaddy)
