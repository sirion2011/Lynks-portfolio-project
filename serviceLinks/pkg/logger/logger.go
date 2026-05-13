package logger

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
)

type Config struct {
	Level  string
	Pretty bool
	LogDir string
}

func New(cfg Config) zerolog.Logger {
	writers := []io.Writer{os.Stdout}

	if cfg.LogDir != "" {
		if err := os.MkdirAll(cfg.LogDir, 0755); err == nil {
			logFile, err := os.OpenFile(
				filepath.Join(cfg.LogDir, "links.log"),
				os.O_CREATE|os.O_APPEND|os.O_WRONLY,
				0644,
			)
			if err == nil {
				writers = append(writers, logFile)
			}
		}
	}

	multi := io.MultiWriter(writers...)

	var output io.Writer = multi
	if cfg.Pretty {
		output = zerolog.ConsoleWriter{Out: multi, TimeFormat: "15:04:05"}
	}

	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	loc := time.FixedZone("MSK", 3*60*60)
	zerolog.TimestampFunc = func() time.Time {
		return time.Now().In(loc)
	}

	return zerolog.New(output).With().Timestamp().Logger()
}
