// Package logger
package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Interface interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Fatal(msg string, args ...any)
}

type Logger struct {
	log *zerolog.Logger
}

func New(level string) Interface {
	log := zerolog.New(zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC1123Z,
		NoColor:    true,
	}).With().Timestamp().Logger()

	var l zerolog.Level
	switch level {
	case "debug":
		l = zerolog.DebugLevel
	case "info":
		l = zerolog.InfoLevel
	case "warn":
		l = zerolog.WarnLevel
	case "error":
		l = zerolog.ErrorLevel
	}

	zerolog.SetGlobalLevel(l)

	return &Logger{
		log: &log,
	}
}

func (l *Logger) Debug(msg string, args ...any) {
	l.msg(zerolog.DebugLevel, msg, args...)
}

func (l *Logger) Info(msg string, args ...any) {
	l.msg(zerolog.InfoLevel, msg, args...)
}

func (l *Logger) Warn(msg string, args ...any) {
	l.msg(zerolog.WarnLevel, msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.msg(zerolog.ErrorLevel, msg, args...)
}

func (l *Logger) Fatal(msg string, args ...any) {
	l.msg(zerolog.FatalLevel, msg, args...)
}

func (l *Logger) msg(level zerolog.Level, msg string, args ...any) {
	if len(args) == 0 {
		l.log.WithLevel(level).Msg(msg)
	} else {
		l.log.WithLevel(level).Msgf(msg, args...)
	}
}
