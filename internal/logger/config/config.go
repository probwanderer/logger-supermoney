package config

type LoggerConfig struct {
	Ts_format  string
	LoggerType string
	LogLevel   string
	BufferSize int
	SinkTypes  []string
}
