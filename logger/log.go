package logger

import (
	"fmt"
	"os"

	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config 日志配置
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

// Logger 日志结构体，嵌入zap.SugaredLogger
type Logger struct {
	*zap.SugaredLogger
}

// New 创建新的logger实例
func New(config Config) (*Logger, error) {
	sugaredLogger, err := createLogger(config)
	if err != nil {
		return nil, err
	}
	return &Logger{sugaredLogger}, nil
}

// createLogger 创建logger实例
func createLogger(config Config) (*zap.SugaredLogger, error) {
	var core zapcore.Core

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        TIME_KEY,
		LevelKey:       LEVEL_KEY,
		NameKey:        NAME_KEY,
		CallerKey:      CALLER_KEY,
		MessageKey:     MESSAGE_KEY,
		StacktraceKey:  STACKTRACE_KEY,
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	var encoder zapcore.Encoder
	switch config.Format {
	case LOGFORMAT_JSON:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	default:
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	level, ok := levelMap[config.Level]
	if !ok {
		return nil, fmt.Errorf("invalid log level: %s", config.Level)
	}

	if len(config.FileName) > 0 {
		// fmt.Println("init logger to file")
		hook := lumberjack.Logger{
			Filename:   config.FileName,
			MaxSize:    config.MaxSize,
			MaxBackups: config.MaxBackups,
			MaxAge:     config.MaxAge,
			Compress:   config.Compress,
		}

		core = zapcore.NewCore(
			encoder,
			zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), zapcore.AddSync(&hook)),
			zap.NewAtomicLevelAt(level),
		)
	} else {
		// fmt.Println("init logger to stdout")
		syncWriter := zapcore.AddSync(os.Stdout)
		core = zapcore.NewCore(encoder, syncWriter, zap.NewAtomicLevelAt(level))
	}

	caller := zap.AddCaller()
	logger := zap.New(core, caller, zap.AddCallerSkip(config.Skip))
	sugaredLogger := logger.Sugar()
	zap.ReplaceGlobals(logger)

	return sugaredLogger, nil
}

// MustNew 创建新的logger实例，如果失败则panic
func MustNew(config Config) *Logger {
	logger, err := New(config)
	if err != nil {
		panic(err)
	}
	return logger
}

// WithError 添加错误字段
func (l *Logger) WithError(err error) *Logger {
	return &Logger{l.SugaredLogger.With("error", err)}
}

// WithContext 添加上下文字段
func (l *Logger) WithContext(ctx interface{}) *Logger {
	return &Logger{l.SugaredLogger.With("context", ctx)}
}

// WithStr 添加字符串字段
func (l *Logger) WithStr(key string, value string) *Logger {
	return &Logger{l.SugaredLogger.With(key, value)}
}

// WithInt 添加整数字段
func (l *Logger) WithInt(key string, value int) *Logger {
	return &Logger{l.SugaredLogger.With(key, value)}
}

// WithBool 添加布尔字段
func (l *Logger) WithBool(key string, value bool) *Logger {
	return &Logger{l.SugaredLogger.With(key, value)}
}

// WithAny 添加任意类型字段
func (l *Logger) WithAny(key string, value interface{}) *Logger {
	return &Logger{l.SugaredLogger.With(key, value)}
}

// With 添加多个字段
func (l *Logger) With(fields ...interface{}) *Logger {
	return &Logger{l.SugaredLogger.With(fields...)}
}
