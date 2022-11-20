package main

import (
	"log"
	"os"

	"github.com/urfave/cli/v2"

	_ "github.com/go-sql-driver/mysql"

	"github.com/Kochava/kind-adamm-s/cmd/servecommand"
)

var Version = "0.0.1.alpha.1"

func main() {
	var (
		err error
		app = cli.NewApp()
	)

	app.Name = "ingestion"
	app.Version = Version
	app.Commands = []*cli.Command{
		servecommand.NewCLICommand(),
	}

	if err = app.Run(os.Args); err != nil {
		log.Println("exiting with error:", err.Error())
		os.Exit(1)
	}
}
