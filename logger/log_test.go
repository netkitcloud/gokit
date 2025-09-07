package logger

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid console logger",
			config: Config{
				Level:  "info",
				Format: "console",
				Skip:   1,
			},
			wantErr: false,
		},
		{
			name: "valid json logger",
			config: Config{
				Level:  "debug",
				Format: "json",
				Skip:   1,
			},
			wantErr: false,
		},
		{
			name: "invalid log level",
			config: Config{
				Level:  "invalid",
				Format: "console",
				Skip:   1,
			},
			wantErr: true,
		},
		{
			name: "valid file logger",
			config: Config{
				Level:    "info",
				Format:   "json",
				FileName: "test.log",
				Skip:     1,
				MaxSize:  1,
				MaxAge:   1,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up test files
			if tt.config.FileName != "" {
				defer os.Remove(tt.config.FileName)
			}

			logger, err := New(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, logger)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, logger)
			assert.NotNil(t, logger.SugaredLogger)
		})
	}
}

func TestMustNewLogger(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		config := Config{
			Level:  "info",
			Format: "console",
			Skip:   1,
		}

		assert.NotPanics(t, func() {
			logger := MustNew(config)
			assert.NotNil(t, logger)
			assert.NotNil(t, logger.SugaredLogger)
		})
	})

	t.Run("invalid config", func(t *testing.T) {
		config := Config{
			Level:  "invalid",
			Format: "console",
			Skip:   1,
		}

		assert.Panics(t, func() {
			MustNew(config)
		})
	})
}

func TestLoggingMethods(t *testing.T) {
	config := Config{
		Level:  "debug",
		Format: "console",
		Skip:   1,
	}

	logger := MustNew(config)

	// Test various logging methods - just verify they don't panic
	assert.NotPanics(t, func() {
		logger.Info("info message")
		logger.Infof("formatted %s", "message")
		logger.Debug("debug message")
		logger.Warn("warning message")
		logger.Error("error message")
	})
}

func TestContextMethods(t *testing.T) {
	config := Config{
		Level:  "debug",
		Format: "json",
		Skip:   1,
	}

	logger := MustNew(config)

	// Test context methods - just verify they don't panic and return valid loggers
	err := errors.New("test error")
	
	assert.NotPanics(t, func() {
		result1 := logger.WithError(err)
		assert.NotNil(t, result1)
		result1.Error("error with context")
		
		result2 := logger.WithStr("user_id", "123")
		assert.NotNil(t, result2)
		result2.Info("user action")
		
		result3 := logger.WithInt("age", 25)
		assert.NotNil(t, result3)
		result3.Info("user info")
		
		result4 := logger.WithBool("active", true)
		assert.NotNil(t, result4)
		result4.Info("user status")
		
		result5 := logger.WithAny("data", map[string]string{"key": "value"})
		assert.NotNil(t, result5)
		result5.Info("complex data")
		
		result6 := logger.WithContext("request-123")
		assert.NotNil(t, result6)
		result6.Info("request context")
		
		// Test chaining
		result7 := logger.WithStr("user_id", "123").WithStr("action", "login")
		assert.NotNil(t, result7)
		result7.Info("chained context")
	})
}

func TestFileOutput(t *testing.T) {
	// Create temporary directory
	tempDir, err := ioutil.TempDir("", "logger-test")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	logFile := filepath.Join(tempDir, "test.log")

	config := Config{
		Level:      "info",
		Format:     "json",
		FileName:   logFile,
		Skip:       1,
		MaxSize:    1, // 1MB
		MaxAge:     1,
		MaxBackups: 3,
		Compress:   true,
	}

	logger := MustNew(config)

	// Log some messages
	logger.Info("message 1")
	logger.WithStr("key", "value").Info("message 2")
	logger.Error("error message")

	// Give some time for the logger to write to file
	time.Sleep(100 * time.Millisecond)

	// Verify file exists and contains expected content
	assert.FileExists(t, logFile)

	content, err := ioutil.ReadFile(logFile)
	require.NoError(t, err)
	output := string(content)

	assert.Contains(t, output, "message 1")
	assert.Contains(t, output, "message 2")
	assert.Contains(t, output, "error message")
	assert.Contains(t, output, "key")
	assert.Contains(t, output, "value")
}

func TestLogLevels(t *testing.T) {
	levels := []string{"debug", "info", "warn", "error", "dpanic", "panic", "fatal"}

	for _, level := range levels {
		t.Run(level, func(t *testing.T) {
			config := Config{
				Level:  level,
				Format: "console",
				Skip:   1,
			}

			logger, err := New(config)
			require.NoError(t, err)
			assert.NotNil(t, logger)

			// Each logger should be able to log at its level without panicking
			assert.NotPanics(t, func() {
				switch level {
				case "debug":
					logger.Debug("debug test")
				case "info":
					logger.Info("info test")
				case "warn":
					logger.Warn("warn test")
				case "error":
					logger.Error("error test")
				case "dpanic":
					logger.DPanic("dpanic test")
				case "panic":
					// Don't actually panic in test
					logger.Info("panic level test")
				case "fatal":
					// Don't actually exit in test
					logger.Info("fatal level test")
				}
			})
		})
	}
}

func TestDifferentFormats(t *testing.T) {
	formats := []string{"console", "json"}

	for _, format := range formats {
		t.Run(format, func(t *testing.T) {
			config := Config{
				Level:  "info",
				Format: format,
				Skip:   1,
			}

			logger := MustNew(config)

			// Test that logging doesn't panic for different formats
			assert.NotPanics(t, func() {
				logger.Info("test message")
			})
		})
	}
}

func TestConcurrentLogging(t *testing.T) {
	config := Config{
		Level:  "info",
		Format: "console",
		Skip:   1,
	}

	logger := MustNew(config)

	// Log concurrently from multiple goroutines - just verify no panics
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Goroutine %d panicked: %v", id, r)
				}
				done <- true
			}()
			
			for j := 0; j < 10; j++ {
				logger.WithInt("goroutine", id).WithInt("iteration", j).Info("concurrent log")
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestErrorHandling(t *testing.T) {
	t.Run("invalid log level", func(t *testing.T) {
		config := Config{
			Level:  "invalid_level",
			Format: "console",
			Skip:   1,
		}

		logger, err := New(config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid log level")
		assert.Nil(t, logger)
	})

	t.Run("invalid file path", func(t *testing.T) {
		config := Config{
			Level:    "info",
			Format:   "console",
			FileName: "/invalid/path/test.log",
			Skip:     1,
		}

		// This should not panic but might create errors when writing
		logger := MustNew(config)
		assert.NotNil(t, logger)
		
		// Logging should not panic even with invalid file path
		assert.NotPanics(t, func() {
			logger.Info("test message")
		})
	})
}

func TestLoggerMethodChaining(t *testing.T) {
	config := Config{
		Level:  "debug",
		Format: "json",
		Skip:   1,
	}

	logger := MustNew(config)

	// Test method chaining - just verify it doesn't panic and returns valid logger
	assert.NotPanics(t, func() {
		result := logger.
			WithStr("user_id", "123").
			WithStr("action", "delete").
			WithInt("item_id", 456).
			WithBool("success", false).
			WithError(fmt.Errorf("permission denied"))
		
		assert.NotNil(t, result)
		result.Error("Failed to delete item")
	})
}

func BenchmarkLogger(b *testing.B) {
	config := Config{
		Level:  "info",
		Format: "console",
		Skip:   1,
	}

	logger := MustNew(config)

	// Redirect stdout to /dev/null to avoid I/O overhead
	oldStdout := os.Stdout
	devNull, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	os.Stdout = devNull
	defer func() {
		devNull.Close()
		os.Stdout = oldStdout
	}()

	b.Run("Info", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Info("benchmark message")
		}
	})

	b.Run("Infof", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.Infof("benchmark %s %d", "message", i)
		}
	})

	b.Run("WithContext", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.WithStr("key", "value").Info("benchmark message")
		}
	})

	b.Run("WithChaining", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			logger.WithStr("key1", "value1").WithStr("key2", "value2").Info("benchmark message")
		}
	})
}