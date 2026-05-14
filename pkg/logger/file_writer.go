package logger

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// dailyFileWriter rotates log output by date.
// File name format: app-YYYY-MM-DD.log inside the configured directory.
type dailyFileWriter struct {
	dir string
	mu  sync.Mutex

	currentDate string
	file        *os.File
}

// newDailyFileWriter creates a writer that rotates files daily under dirPath.
// It creates the directory if it does not exist.
func newDailyFileWriter(dirPath string) (*dailyFileWriter, error) {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return nil, err
	}
	w := &dailyFileWriter{dir: dirPath}
	if err := w.rotate(time.Now()); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *dailyFileWriter) rotate(t time.Time) error {
	dateStr := t.Format("2006-01-02")
	if w.currentDate == dateStr && w.file != nil {
		return nil
	}
	path := filepath.Join(w.dir, "app-"+dateStr+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	old := w.file
	w.file = f
	w.currentDate = dateStr
	if old != nil {
		_ = old.Close()
	}
	return nil
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	today := time.Now().Format("2006-01-02")
	if today != w.currentDate {
		if err := w.rotate(time.Now()); err != nil {
			return 0, err
		}
	}
	return w.file.Write(p)
}

func (w *dailyFileWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		return w.file.Sync()
	}
	return nil
}

func (w *dailyFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		err := w.file.Close()
		w.file = nil
		return err
	}
	return nil
}

// NewWithFileWriter creates a zap.Logger that writes to both stdout and a daily-rotating file.
// If enableFile is false or dirPath is empty, it behaves like New().
func NewWithFileWriter(level, format string, enableFile bool, dirPath string) (*zap.Logger, io.Closer, error) {
	var zapLevel zapcore.Level
	if err := zapLevel.UnmarshalText([]byte(level)); err != nil {
		zapLevel = zapcore.InfoLevel
	}

	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "ts"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder

	var encoder zapcore.Encoder
	if format == "console" {
		encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	}

	cores := []zapcore.Core{}

	// Stdout core (always present).
	stdoutCore := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		zapLevel,
	)
	cores = append(cores, stdoutCore)

	var closer io.Closer = io.NopCloser(nil)

	// File core (optional, daily-rotating).
	if enableFile && dirPath != "" {
		fw, err := newDailyFileWriter(dirPath)
		if err != nil {
			return nil, nil, err
		}
		closer = fw
		fileCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderCfg), // always JSON for files
			zapcore.AddSync(fw),
			zapLevel,
		)
		cores = append(cores, fileCore)
	}

	core := zapcore.NewTee(cores...)
	return zap.New(core, zap.WithCaller(true)), closer, nil
}