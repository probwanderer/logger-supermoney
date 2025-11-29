package strategy

import "time"

type Standard struct {
}

func (s *Standard) GetTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func NewStandardTimestamp() *Standard {
	return &Standard{}
}
