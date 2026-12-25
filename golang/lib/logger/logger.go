package logger

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var globalLogger *Logger
var once sync.Once

// Logger struct

type Logger struct {
	zapLogger      *zap.Logger
	retryBuffer    []LogEntry
	bufferLock     sync.Mutex
	circuitOpen    bool
	lastFailTime   time.Time
	externalQueue  func(LogEntry) error // Function to send logs to an external queue
	persistentFile string               // File for persistent storage
}

// LogEntry defines structured log format

type LogEntry struct {
	Timestamp  time.Time              `json:"timestamp"`
	Level      string                 `json:"level"`
	Message    string                 `json:"message"`
	Ctx        map[string]interface{} `json:"ctx,omitempty"`
	Err        string                 `json:"err,omitempty"`
	Trace      string                 `json:"trace,omitempty"`
	QueueState string                 `json:"queue_state"`
}

// InitLogger initializes the global logger
func InitLogger(externalQueue func(LogEntry) error, persistentFile string) {
	once.Do(func() {
		globalLogger = NewLogger(externalQueue, persistentFile)
	})
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	return globalLogger
}

// NewLogger initializes the logger
func NewLogger(externalQueue func(LogEntry) error, persistentFile string) *Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapLogger, _ := config.Build()

	logger := &Logger{
		zapLogger:      zapLogger,
		externalQueue:  externalQueue,
		persistentFile: persistentFile,
		retryBuffer:    []LogEntry{},
		circuitOpen:    false,
	}

	go logger.retryFailedLogs() // Start background retry worker
	return logger
}

// Log method

// check the ctx is every used in this function
func (l *Logger) Log(ctx context.Context, level string, message string, err error, trace string, extraFields ...map[string]interface{}) {
	var fields map[string]interface{}
	if len(extraFields) > 0 {
		fields = extraFields[0]
	} else {
		fields = nil
	}

	logEntry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Ctx:       fields,
		Trace:     trace,
		Err:       "",
	}

	if err != nil {
		logEntry.Err = err.Error()
	}

	queueErr := l.sendToQueue(logEntry)
	if queueErr != nil {
		logEntry.QueueState = "failed"
		l.bufferFailedLog(logEntry)
	} else {
		logEntry.QueueState = "sent"
	}

	// Log to Zap
	l.zapLogger.Info(message,
		zap.String("level", level),
		zap.Any("ctx", logEntry.Ctx),
		zap.String("err", logEntry.Err),
		zap.String("trace", logEntry.Trace),
		zap.String("queue_state", logEntry.QueueState),
	)
}

// Wrapper methods for different log levels
func Info(ctx context.Context, message string, extraFields ...map[string]interface{}) {
	GetLogger().Log(ctx, "info", message, nil, "", extraFields...)
}

func Warn(ctx context.Context, message string, extraFields ...map[string]interface{}) {
	GetLogger().Log(ctx, "warn", message, nil, "", extraFields...)
}

func Error(ctx context.Context, message string, err error, extraFields ...map[string]interface{}) {
	GetLogger().Log(ctx, "error", message, err, "", extraFields...)
}

func Debug(ctx context.Context, message string, extraFields ...map[string]interface{}) {
	GetLogger().Log(ctx, "debug", message, nil, "", extraFields...)
}

func Fatal(ctx context.Context, message string, err error, extraFields ...map[string]interface{}) {
	GetLogger().Log(ctx, "fatal", message, err, "", extraFields...)
	os.Exit(1)
}

// sendToQueue attempts to send a log entry to the queue
func (l *Logger) sendToQueue(entry LogEntry) error {
	if l.circuitOpen {
		return errors.New("circuit breaker open")
	}

	err := l.externalQueue(entry)
	if err != nil {
		l.lastFailTime = time.Now()
		return err
	}

	return nil
}

// bufferFailedLog stores logs for retry
func (l *Logger) bufferFailedLog(entry LogEntry) {
	l.bufferLock.Lock()
	defer l.bufferLock.Unlock()
	l.retryBuffer = append(l.retryBuffer, entry)
}

// retryFailedLogs retries sending logs to the queue
func (l *Logger) retryFailedLogs() {
	for {
		if len(l.retryBuffer) == 0 {
			time.Sleep(5 * time.Second)
			continue
		}

		l.bufferLock.Lock()
		entries := l.retryBuffer
		l.retryBuffer = []LogEntry{}
		l.bufferLock.Unlock()

		for _, entry := range entries {
			if err := l.sendToQueue(entry); err != nil {
				l.bufferFailedLog(entry) // Re-buffer log if still failing
			}
		}
	}
}

// Persist logs to file if all retries fail
func (l *Logger) persistLogs(entries []LogEntry) {
	file, _ := os.OpenFile(l.persistentFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()

	encoder := json.NewEncoder(file)
	for _, entry := range entries {
		_ = encoder.Encode(entry)
	}
}
