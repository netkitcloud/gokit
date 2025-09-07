# Logger

基于 zap 的高性能结构化日志库。

## 特性

- 基于 zap 的高性能日志
- 支持控制台和文件输出
- 支持日志文件自动切割和压缩
- 支持结构化日志和上下文字段
- 类型安全，无需初始化检查

## 快速开始

```go
package main

import (
    "github.com/netkitcloud/gokit/logger"
)

func main() {
    // 创建配置
    config := logger.Config{
        Level:  "info",
        Format: "console",
        Skip:   1,
    }

    // 创建 logger
    log := logger.MustNew(config)

    // 基本使用
    log.Info("应用启动")
    log.WithStr("user_id", "123").Info("用户登录")
    
    // 错误处理
    err := fmt.Errorf("something went wrong")
    log.WithError(err).Error("操作失败")
}
```

## 配置

### Config 结构体

```go
type Config struct {
    Level      string // 日志级别: debug, info, warn, error, dpanic, panic, fatal
    Format     string // 输出格式: json, console
    FileName   string // 日志文件路径，为空则输出到控制台
    Skip       int    // 跳过的调用栈层数
    MaxSize    int    // 每个日志文件最大尺寸(MB)
    MaxAge     int    // 日志文件最大保存天数
    MaxBackups int    // 最大备份数量
    Compress   bool   // 是否压缩备份文件
}
```

### 日志级别

- `debug`: 调试信息
- `info`: 一般信息  
- `warn`: 警告信息
- `error`: 错误信息
- `dpanic`: 开发环境 panic
- `panic`: panic 信息
- `fatal`: 致命错误

### 输出格式

- `console`: 控制台格式
- `json`: JSON 格式

## API 方法

### 基础日志方法

```go
log.Info("hello world")
log.Infof("hello %s", "world")
log.Debug("debug info")
log.Warn("warning message")
log.Error("error occurred")
```

### 上下文字段

```go
// 添加字段
log.WithStr("user_id", "123").Info("用户登录")
log.WithInt("age", 25).Info("用户信息")
log.WithBool("active", true).Info("用户状态")
log.WithAny("data", complexStruct).Info("复杂数据")

// 添加错误
log.WithError(err).Error("操作失败")

// 添加上下文
log.WithContext(requestID).Info("请求处理")

// 链式调用
log.
    WithStr("user_id", "123").
    WithStr("action", "delete").
    WithError(err).
    Error("删除用户失败")
```

## 文件输出

```go
config := logger.Config{
    Level:      "debug",
    Format:     "json",
    FileName:   "app.log",
    Skip:       1,
    MaxSize:    100,  // MB
    MaxAge:     30,   // 天
    MaxBackups: 10,
    Compress:   true,
}

log := logger.MustNew(config)
log.Info("日志将写入文件")
```

## 创建方式

```go
// 方式1：MustNew (失败时 panic)
log := logger.MustNew(config)

// 方式2：New (手动处理错误)
log, err := logger.New(config)
if err != nil {
    panic(fmt.Sprintf("创建 logger 失败: %v", err))
}
```

## 注意事项

- 线程安全：每个 Logger 实例是线程安全的
- 性能：在高频调用场景，建议使用适当的日志级别
- 文件权限：确保程序有写入日志文件的权限
- 磁盘空间：合理配置日志文件大小和保留策略

## 许可证

MIT License