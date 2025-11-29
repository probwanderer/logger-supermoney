package timestamp

import (
	"errors"

	"github.com/logger/internal/timestamp/strategy"
)

type Timestamp interface {
	GetTimestamp() string
}

func SelectTimestampStrategy(format string) (Timestamp, error) {
	switch format {
	case "STANDARD":
		return strategy.NewStandardTimestamp(), nil
	}
	return nil, errors.New("unsupported timestamp format")
}
