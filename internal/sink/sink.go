package sink

import (
	"github.com/logger/internal/message"
)

type Sink interface {
	Write(msg message.Message)
}

type BaseSink struct {
	MinLevel message.LogLevel
}

func InitialiseSinks(sinkTypes []string, minLevel message.LogLevel) []Sink {
	var sinks []Sink
	for _, sinkType := range sinkTypes {
		switch sinkType {
		default:
			sinks = append(sinks, NewStdout(minLevel))
		}
	}
	return sinks
}
