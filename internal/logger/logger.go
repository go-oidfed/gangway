package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"

	oidfed "github.com/go-oidfed/lib"

	"github.com/go-oidfed/gangway/internal/config"
)

// Log is the package-level zerolog.Logger used throughout gangway.
var Log = defaultLogger()

// accessWriter is where HTTP access log lines are written.
var accessWriter = io.Discard

func defaultLogger() zerolog.Logger {
	return zerolog.New(
		zerolog.ConsoleWriter{
			Out:        os.Stderr,
			NoColor:    true,
			TimeFormat: time.RFC3339,
		},
	).With().Timestamp().Logger().Level(zerolog.InfoLevel)
}

// Init configures the logger from the given logging configuration and routes
// the go-oidfed library's internal logger to the same destination and level.
func Init(cfg config.LoggingConf) {
	zerolog.TimeFieldFormat = time.RFC3339
	lvl := parseLevel(cfg.Internal.Level)

	var writers []io.Writer
	if cfg.Internal.StdErr {
		writers = append(writers, buildLogWriter(os.Stderr, cfg.Internal.StdErrFormat, false))
	}
	if cfg.Internal.Dir != "" {
		writers = append(
			writers, buildLogWriter(mustGetFile(cfg.Internal.Dir, "gangway.log"), cfg.Internal.DirFormat, true),
		)
	}

	var out io.Writer
	switch len(writers) {
	case 0:
		out = io.Discard
	case 1:
		out = writers[0]
	default:
		out = io.MultiWriter(writers...)
	}

	Log = zerolog.New(out).With().Timestamp().Logger().Level(lvl)
	zerolog.SetGlobalLevel(lvl)
	oidfed.SetLogLevel(lvl)
	oidfed.SetLogOutput(out)
}

// InitAccessLogging configures the HTTP access log writer.
func InitAccessLogging(cfg config.AccessLoggingConf) {
	var writers []io.Writer
	if cfg.StdErr {
		writers = append(writers, os.Stderr)
	}
	if cfg.Dir != "" {
		writers = append(writers, mustGetFile(cfg.Dir, "access.log"))
	}

	switch len(writers) {
	case 0:
		accessWriter = io.Discard
	case 1:
		accessWriter = writers[0]
	default:
		accessWriter = io.MultiWriter(writers...)
	}
}

// AccessWriter returns the writer access log lines are written to.
func AccessWriter() io.Writer {
	return accessWriter
}

// SetAccessWriter overrides the access log writer (used by tests).
func SetAccessWriter(w io.Writer) {
	accessWriter = w
}

// mustGetFile opens (creating if needed) the log file dir/name and returns it
// as an append-only writer.
func mustGetFile(dir, name string) io.Writer {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		panic(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		panic(err)
	}
	return f
}

// buildLogWriter wraps out with the appropriate zerolog writer for the given
// format. "json" (or empty) passes raw JSON through; any other value produces a
// zerolog.ConsoleWriter. noColor disables ANSI color codes (for file output).
func buildLogWriter(out io.Writer, format string, noColor bool) io.Writer {
	switch strings.ToLower(format) {
	case "json", "":
		return out
	default: // "console"
		return zerolog.ConsoleWriter{
			Out:        out,
			NoColor:    noColor,
			TimeFormat: time.RFC3339,
		}
	}
}

// WithError returns a FieldLogger that attaches the given error to all
// subsequent log statements.
func WithError(err error) *FieldLogger {
	return &FieldLogger{
		logger: new(Log),
		err:    err,
	}
}

// FieldLogger attaches context (an error and/or structured fields) to log
// statements produced through its terminal methods.
type FieldLogger struct {
	logger *zerolog.Logger
	err    error
	fields map[string]any
}

func (f *FieldLogger) event(level zerolog.Level) *zerolog.Event {
	e := f.logger.WithLevel(level)
	if f.err != nil {
		e = e.Err(f.err)
	}
	for k, v := range f.fields {
		e = e.Interface(k, v)
	}
	return e
}

// Error logs at error level.
func (f *FieldLogger) Error(msg string) {
	f.event(zerolog.ErrorLevel).Msg(msg)
}

// Warn logs at warn level.
func (f *FieldLogger) Warn(msg string) {
	f.event(zerolog.WarnLevel).Msg(msg)
}

// Info logs at info level.
func (f *FieldLogger) Info(msg string) {
	f.event(zerolog.InfoLevel).Msg(msg)
}

func parseLevel(level string) zerolog.Level {
	l, err := zerolog.ParseLevel(level)
	if err != nil {
		Log.Warn().Str("level", level).Msg("unknown log level, falling back to info")
		return zerolog.InfoLevel
	}
	return l
}

// Info logs at info level.
func Info(args ...any) {
	Log.Info().Msg(fmt.Sprint(args...))
}

// Infof logs at info level with a format string.
func Infof(format string, args ...any) {
	Log.Info().Msgf(format, args...)
}

// Warn logs at warn level.
func Warn(args ...any) {
	Log.Warn().Msg(fmt.Sprint(args...))
}

// Error logs at error level.
func Error(args ...any) {
	Log.Error().Msg(fmt.Sprint(args...))
}

// Fatal logs at fatal level and exits.
func Fatal(args ...any) {
	Log.Fatal().Msg(fmt.Sprint(args...))
}
