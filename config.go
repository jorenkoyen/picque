package main

import (
	"flag"
	"time"

	"github.com/jorenkoyen/go-logger"
	"github.com/magiconair/properties"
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

func ParseConfig(args []string) Config {
	// read from properties file
	c := Config{}
	filename := getFilenameFromArgs(args)
	p := properties.MustLoadFile(filename, properties.UTF8)

	// logger configuration
	c.Log.Level = p.GetString("log.level", logger.LevelInfoValue)
	c.Log.Pretty = p.GetBool("log.pretty", false)

	// app configuration
	c.App.ListenAddress = p.GetString("app.listen_address", "0.0.0.0:8080")
	c.App.WebDirectory = p.GetString("app.web_directory", "/opt/picque/web")
	c.App.ImageDirectory = p.GetString("app.image_directory", "/opt/picque/uploads")
	c.App.ProcessInterval = p.GetParsedDuration("app.process_interval", time.Second*10)

	return c
}

func getFilenameFromArgs(args []string) string {
	var filename string

	set := flag.NewFlagSet("picque", flag.ExitOnError)
	set.StringVar(&filename, "config", "/etc/picque/config.properties", "The location of the configuration file")
	_ = set.Parse(args)

	return filename
}
