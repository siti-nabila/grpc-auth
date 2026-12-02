package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

type (
	LoggerMode string
	Loggers    struct {
		DB   *logrus.Logger
		HTTP *logrus.Logger
	}
)

const (
	JSONMode LoggerMode = "json"
	TextMode LoggerMode = "text"
	dirLog   string     = "logs"
)

var (
	Logs     *Loggers
	logFiles [2]*lumberjack.Logger
)

func InitLog(modes ...LoggerMode) error {
	format := string(TextMode)
	for _, mode := range modes {
		if mode == JSONMode {
			format = string(JSONMode)
			break
		}
	}
	return InitLogFormats(format, format)
}

// InitLogFormats configures the two loggers independently. stdout is a legacy
// alias for text formatting. Both formats continue to use the existing sinks.
func InitLogFormats(httpMode, dbMode string) error {
	for _, mode := range []string{httpMode, dbMode} {
		switch LoggerMode(mode) {
		case "", "stdout", TextMode, JSONMode:
		default:
			return fmt.Errorf("unsupported logger format; expected text or json")
		}
	}

	path, err := filepath.Abs(dirLog)
	if err != nil {
		return fmt.Errorf("resolve log directory: %w", err)
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("create log directory: %w", err)
	}
	if err := CloseLog(); err != nil {
		return err
	}
	logFiles = [2]*lumberjack.Logger{
		newLogFile(filepath.Join(path, "http.log")),
		newLogFile(filepath.Join(path, "db.log")),
	}
	Logs = &Loggers{
		HTTP: NewLogger(httpMode, logFiles[0], true),
		DB:   NewLogger(dbMode, logFiles[1], true),
	}
	return nil
}

// CloseLog closes the file handles after all log producers have stopped.
func CloseLog() error {
	var err error
	for _, file := range logFiles {
		if file != nil {
			err = errors.Join(err, file.Close())
		}
	}
	logFiles = [2]*lumberjack.Logger{}
	return err
}

func newLogFile(name string) *lumberjack.Logger {
	return &lumberjack.Logger{
		Filename:   name,
		MaxSize:    20, // MiB
		MaxAge:     30, // days
		MaxBackups: 10,
		Compress:   true,
	}
}
