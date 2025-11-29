package logger

import (
	"errors"

	"github.com/logger/internal/logger/config"
	strategies "github.com/logger/internal/logger/strategy"
	"github.com/logger/internal/logger/strategy/async"
	"github.com/logger/internal/logger/strategy/sync"
	"github.com/logger/internal/message"
	"github.com/logger/internal/sink"
	"github.com/logger/internal/timestamp"
)

type Logger interface {
	Log(content string, level message.LogLevel)
}

func NewLogger(cfg config.LoggerConfig) (Logger, error) {
	minLevel, err := strategies.ParseLogLevel(cfg.LogLevel)
	if err != nil {
		return nil, err
	}
	timeStampStrategy, err := timestamp.SelectTimestampStrategy(cfg.Ts_format)
	if err != nil {
		return nil, err
	}

	baseLogger := strategies.Logger{
		Timestamp: timeStampStrategy,
		Sinks:     sink.InitialiseSinks(cfg.SinkTypes, minLevel),
	}
	switch cfg.LoggerType {
	case "ASYNC":
		return async.NewAsyncLogger(baseLogger, cfg.BufferSize), nil
	case "SYNC":
		return sync.NewSyncLogger(baseLogger), nil
	}

	return nil, errors.New("invalid logger configs")
}
