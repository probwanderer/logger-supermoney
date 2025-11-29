package async

import (
	strategy "github.com/logger/internal/logger/strategy"
	"github.com/logger/internal/message"
)

type AsyncStrategy struct {
	strategy.Logger
	buffer chan message.Message
}

func (s *AsyncStrategy) Log(content string, level message.LogLevel) {
	msg := message.Message{
		Level:     level,
		Content:   content,
		Timestamp: s.Logger.Timestamp.GetTimestamp(),
	}
	s.buffer <- msg
}

func (s *AsyncStrategy) process() {
	for msg := range s.buffer {
		for _, sink := range s.Logger.Sinks {
			sink.Write(msg)
		}
	}
}

func NewAsyncLogger(base strategy.Logger, bufferSize int) *AsyncStrategy {
	asyncProcessor := &AsyncStrategy{
		Logger: base,
		buffer: make(chan message.Message, bufferSize),
	}
	go asyncProcessor.process()
	return asyncProcessor
}
