package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Environment    string
	LogDirectory   string
	ConsoleEnabled bool
}

func New(cfg Config) *zerolog.Logger {
	// ensure log directory is not empty
	if cfg.LogDirectory != "" {
		if err := os.MkdirAll(cfg.LogDirectory, 0755); err != nil {
			log.Fatal().Err(err).Str("dir", cfg.LogDirectory).Msg("failed to create log directory")
		}
	}

	// build log writers
	var writers []io.Writer

	// Console output (dev)
	if cfg.ConsoleEnabled || cfg.Environment == "development" {
		writers = append(writers, zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		})
	}

	// fIle output with daily rotations
	if cfg.LogDirectory != "" {
		fileWriter := &dailyWriter{
			directory: cfg.LogDirectory,
			prefix:    "log",
		}
		writers = append(writers, fileWriter)
	}

	// multi writers
	multi := io.MultiWriter(writers...)

	// set global level
	level := zerolog.InfoLevel

	if cfg.Environment == "development" {
		level = zerolog.DebugLevel
	}

	zerolog.SetGlobalLevel(level)

	// create logger
	logger := zerolog.New(multi).With().Timestamp().Logger()

	return &logger
}

// dailyWriter handles automatic rotations by date
type dailyWriter struct {
	directory   string
	prefix      string
	currentDate string
	file        *os.File
}

func (w *dailyWriter) Write(p []byte) (n int, err error) {
	today := time.Now().Format("2006-01-02")

	// rotate if date changed
	if today != w.currentDate {
		if w.file != nil {
			w.file.Close()
		}

		filename := filepath.Join(w.directory, fmt.Sprintf("%s-%s.log", w.prefix, today))

		f, err := os.OpenFile(filename, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)

		if err != nil {
			return 0, err
		}

		w.file = f
		w.currentDate = today
	}

	return w.file.Write(p)
}
