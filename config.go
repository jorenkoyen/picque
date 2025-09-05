package main

import (
	"time"

	"github.com/jorenkoyen/go-logger"
)

type Config struct {
	Log struct {
		Level  string
		Pretty bool
	}

	App struct {
		ListenAddress   string
		WebDirectory    string
		ImageDirectory  string
		ProcessInterval time.Duration
	}
}

func ParseConfig() Config {
	c := Config{}

	c.Log.Level = logger.LevelTraceValue
	c.Log.Pretty = true

	c.App.ListenAddress = "0.0.0.0:8080"
	c.App.WebDirectory = "dist"
	c.App.ImageDirectory = ".local/uploads"
	c.App.ProcessInterval = time.Second
	return c
}
