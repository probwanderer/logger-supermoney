package strategies

import (
	"errors"

	"github.com/logger/internal/message"
	"github.com/logger/internal/sink"
	"github.com/logger/internal/timestamp"
)

type LoggingStrategy interface {
	Log(content string, level message.LogLevel)
}

type Logger struct {
	Timestamp timestamp.Timestamp
	Sinks     []sink.Sink
}

func ParseLogLevel(level string) (message.LogLevel, error) {
	switch level {
	case "DEBUG":
		return message.DEBUG, nil
	case "INFO":
		return message.INFO, nil
	case "WARN":
		return message.WARN, nil
	case "ERROR":
		return message.ERROR, nil
	case "FATAL":
		return message.FATAL, nil
	default:
		return message.DEBUG, errors.New("unsupported log level")
	}
}
