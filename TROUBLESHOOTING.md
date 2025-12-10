# Go 模块下载问题排查指南

## 问题描述
在使用 `start-backend.sh` 或 `start-all.sh` 启动服务时，可能会遇到 `proxy.golang.org` 超时问题，导致依赖下载失败。

## 解决方案

### 1. 代理配置已内置
脚本中已经配置了国内的 Go 代理：
```bash
export GOPROXY=https://goproxy.cn,direct
export GOPROXY_TIMEOUT=30s
```

### 2. 其他可用的 Go 代理
如果默认代理仍然有问题，可以尝试以下代理：

- 阿里云：`https://mirrors.aliyun.com/goproxy/`
- 腾讯云：`https://mirrors.cloud.tencent.com/go/`
- 百度云：`https://goproxy.baidu.com/`
- 七牛云：`https://goproxy.cn/`（默认使用）

### 3. 手动设置代理
如果需要临时更改代理设置，可以在运行脚本前设置环境变量：

```bash
# 使用阿里云代理
export GOPROXY=https://mirrors.aliyun.com/goproxy/

# 或者使用多个代理，自动切换
export GOPROXY=https://goproxy.cn,https://mirrors.aliyun.com/goproxy/,direct

# 运行启动脚本
./start-backend.sh
```

### 4. 直接从源下载
如果所有代理都不可用，可以尝试直接从源下载（不使用代理）：

```bash
export GOPROXY=direct
./start-backend.sh
```

### 5. 增加超时时间
可以增加代理超时时间：

```bash
export GOPROXY_TIMEOUT=60s
./start-backend.sh
```

### 6. 检查网络连接
- 确保网络连接正常
- 检查防火墙是否阻止了对 Go 模块代理的访问
- 尝试使用 `ping` 或 `curl` 测试代理连接：
  ```bash
  curl -v https://goproxy.cn
  ```

## 常见错误及解决方法

### 错误：`dial tcp: lookup proxy.golang.org`
这表示无法解析 proxy.golang.org 的域名。解决方法：使用国内代理或检查 DNS 设置。

### 错误：`connect: connection refused`
连接被拒绝。解决方法：更换代理或检查网络设置。

### 错误：`context deadline exceeded`
超时错误。解决方法：增加超时时间或更换更快的代理。

## 缓存问题
如果遇到依赖版本冲突或缓存问题，可以清理 Go 模块缓存：

```bash
go clean -modcache
./start-backend.sh
```
