package sync

import (
	strategy "github.com/logger/internal/logger/strategy"
	"github.com/logger/internal/message"
)

type SyncStrategy struct {
	strategy.Logger
}

func (s *SyncStrategy) Log(content string, level message.LogLevel) {
	msg := message.Message{
		Level:     level,
		Content:   content,
		Timestamp: s.Logger.Timestamp.GetTimestamp(),
	}
	for _, sink := range s.Logger.Sinks {
		sink.Write(msg)
	}
}

func NewSyncLogger(base strategy.Logger) *SyncStrategy {
	return &SyncStrategy{
		Logger: base,
	}
}
