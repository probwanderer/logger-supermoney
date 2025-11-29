package sink

import (
	"fmt"

	"github.com/logger/internal/message"
)

type Stdout struct {
	BaseSink
}

func (s *Stdout) Write(msg message.Message) {
	// SKIP lower level messages??
	if msg.Level >= s.MinLevel {
		fmt.Printf("%s [%s] %s\n", msg.Timestamp, msg.Level.String(), msg.Content)
	}
}

func NewStdout(minLevel message.LogLevel) *Stdout {
	return &Stdout{
		BaseSink: BaseSink{
			MinLevel: minLevel,
		},
	}
}
