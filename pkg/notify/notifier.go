// Package notify provides notification functionality for backup tasks
package notify

import (
	"context"
	"time"

	"github.com/ximing/cloudsync/pkg/logger"
)

// Level represents the notification level
type Level string

const (
	// LevelAlways always send notification
	LevelAlways Level = "always"
	// LevelOnError only send notification on error
	LevelOnError Level = "on-error"
	// LevelNever never send notification
	LevelNever Level = "never"
)

// Result represents a task execution result for notification
type Result struct {
	TaskName     string
	Status       string
	Duration     time.Duration
	FileCount    int
	SuccessCount int
	FailedCount  int
	SkippedCount int
	BytesTotal   int64
	BytesSuccess int64
	Error        string
	StartTime    time.Time
	EndTime      time.Time
}

// Notifier is the interface for notification implementations
type Notifier interface {
	// Send sends a notification with the given result
	Send(ctx context.Context, result *Result) error
	// ShouldNotify returns true if notification should be sent for the given result
	ShouldNotify(result *Result) bool
}

// Config represents notification configuration
type Config struct {
	Enabled    bool
	APIURL     string
	MsgType    string
	HTMLHeight int
	Level      Level
	Template   string
}

// DefaultConfig returns default notification configuration
func DefaultConfig() Config {
	return Config{
		Enabled:    false,
		MsgType:    "html",
		HTMLHeight: 350,
		Level:      LevelOnError,
		Template:   DefaultTemplate,
	}
}

// DefaultTemplate is the default notification message template
const DefaultTemplate = `<h3>备份任务 {{.TaskName}} {{if eq .Status "success"}}成功{{else}}失败{{end}}</h3>
<p><strong>状态:</strong> {{.Status}}</p>
<p><strong>耗时:</strong> {{.Duration}}</p>
<p><strong>文件数:</strong> {{.SuccessCount}}/{{.FileCount}} 成功{{if gt .FailedCount 0}}, {{.FailedCount}} 失败{{end}}</p>
<p><strong>数据量:</strong> {{formatBytes .BytesSuccess}}</p>
{{if .Error}}<p style="color: red;"><strong>错误:</strong> {{.Error}}</p>{{end}}
<p><small>开始时间: {{.StartTime.Format "2006-01-02 15:04:05"}}</small></p>`

// disabledNotifier keeps the notify hook and does not call an external service.
type disabledNotifier struct{}

func (n disabledNotifier) ShouldNotify(*Result) bool { return false }

func (n disabledNotifier) Send(context.Context, *Result) error { return nil }

// NewNotifier returns a notifier that does not send.
func NewNotifier(Config, *logger.Logger) Notifier {
	return disabledNotifier{}
}

// ParseLevel parses a level string
func ParseLevel(s string) Level {
	switch s {
	case "always":
		return LevelAlways
	case "on-error", "on_error":
		return LevelOnError
	case "never":
		return LevelNever
	default:
		return LevelOnError
	}
}
