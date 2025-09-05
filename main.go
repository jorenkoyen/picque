package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/jorenkoyen/go-logger"
	"github.com/jorenkoyen/go-logger/log"
	"github.com/jorenkoyen/picque/server"
	"github.com/jorenkoyen/picque/service"
)

func run(ctx context.Context, args []string) error {
	config := ParseConfig(args)

	configureLogger(config)

	// create services
	uploadSvc := service.NewUploadService(config.App.ImageDirectory)
	processorSvc := service.NewImageProcessor(uploadSvc, config.App.ProcessInterval)

	// start image processor on separate go routing
	go processorSvc.Start(ctx)

	// create & start HTTP server
	httpServer := server.NewServer(config.App.WebDirectory, uploadSvc)
	if err := httpServer.Start(ctx, config.App.ListenAddress); err != nil {
		return err
	}

	return nil
}

func configureLogger(config Config) {
	var formatter logger.Formatter = logger.NewTextFormatter()
	if config.Log.Pretty {
		formatter = logger.NewPrettyFormatter()
	}

	log.SetDefaultOptions(logger.Options{
		Level:     logger.ParseLevel(config.Log.Level),
		Formatter: formatter,
		Name:      "main",
		Writer:    os.Stdout,
	})
}

func main() {
	// parent context that will be cancelled on interrupt/terminate
	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
