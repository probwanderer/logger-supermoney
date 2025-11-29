package main

import (
	"fmt"

	"github.com/logger/internal/logger"
	"github.com/logger/internal/logger/config"
	"github.com/logger/internal/message"
)

func main() {
	testSyncLogger()

	testAsyncLogger()
}

func testSyncLogger() {
	// Sync Logger
	syncConfig := config.LoggerConfig{
		Ts_format:  "STANDARD",
		LoggerType: "SYNC",
		LogLevel:   "INFO",
		SinkTypes:  []string{"STDOUT"},
	}

	syncLogger, err := logger.NewLogger(syncConfig)
	if err != nil {
		panic(err)
	}
	syncLogger.Log("This is an INFO message", message.INFO)
	syncLogger.Log("This is an ERROR message", message.ERROR)
}

func testAsyncLogger() {

	asyncConfig := config.LoggerConfig{
		Ts_format:  "STANDARD",
		LoggerType: "ASYNC",
		LogLevel:   "DEBUG",
		BufferSize: 10,
		SinkTypes:  []string{"STDOUT"},
	}

	asyncLogger, err := logger.NewLogger(asyncConfig)
	if err != nil {
		panic(err)
	}

	for i := 0; i < 5; i++ {
		asyncLogger.Log(fmt.Sprintf("Async message %d", i), message.INFO)
	}
}
