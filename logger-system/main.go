package main

import (
	"fmt"

	"lld/logger-system/appender"
	"lld/logger-system/builder"
	"lld/logger-system/formatter"
	"lld/logger-system/level"
	"lld/logger-system/logger"
)

func main() {
	fileAppender, err := appender.NewFileAppender("app.log")
	if err != nil {
		fmt.Println("failed to open log file:", err)
		return
	}
	defer fileAppender.Close()

	chain := builder.NewLoggerBuilder().
		AddHandler(level.DEBUG, formatter.PlainFormatter{}, appender.NewConsoleAppender()).
		AddHandler(level.ERROR, formatter.PlainFormatter{}, fileAppender).
		Build()

	log := logger.InitLogger(chain)

	log.Debug("cache warmed in 12ms")
	log.Info("server listening on :8080")
	log.Warn("connection pool at 80% capacity")
	log.Error("failed to reach payments service")
	log.Fatal("out of memory, shutting down")
}
