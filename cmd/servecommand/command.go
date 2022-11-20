package servecommand

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/urfave/cli/v2"
)

type Command struct {
	config *Config
	flags  []cli.Flag
}

func NewCommand() *Command {
	return &Command{
		config: NewConfig(),
	}
}

func NewCLICommand() *cli.Command {
	var cmd = NewCommand()

	return &cli.Command{
		Name:        "serve",
		Description: "",
		Flags:       cmd.Flags(),
		Action:      cmd.Action,
	}
}

func (cmd *Command) Flags() []cli.Flag {
	if cmd.flags != nil {
		return cmd.flags
	}

	cmd.flags = []cli.Flag{
		&cli.StringFlag{
			Name:        "http-addr",
			EnvVars:     []string{"HTTP_ADDR"},
			Value:       ":8080",
			Destination: &cmd.config.HTTPAddr,
		},
		&cli.StringFlag{
			Name:        "database-dsn",
			EnvVars:     []string{"DATABASE_DSN"},
			Value:       "user:password@tcp(127.0.0.1:3306)/database",
			Destination: &cmd.config.MySQLDSN,
		},
	}

	return cmd.flags
}

func (cmd *Command) Action(cliCtx *cli.Context) error {
	var (
		err                  error
		appCtx, appCtxCancel = signal.NotifyContext(context.Background(), os.Interrupt)

		db *sql.DB

		movieLister       MovieLister
		moviesListHandler http.Handler

		server *http.Server
		mux    = http.NewServeMux()
	)

	defer func() {
		appCtxCancel()
	}()

	if db, err = sql.Open("mysql", cmd.config.MySQLDSN); err != nil {
		return fmt.Errorf("error openning db connection: %w", err)
	}

	movieLister = NewSQLMovieLister(db)

	mux.Handle("/movies", moviesListHandler)

	server = &http.Server{
		Addr:    cmd.config.HTTPAddr,
		Handler: mux,
	}

	go func() {
		<-appCtx.Done()

		shutdownTimeoutCtx, shutdownTimeoutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownTimeoutCancel()

		server.Shutdown(shutdownTimeoutCtx)
	}()

	err = server.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		slog.Info("server shutdown")
	} else if err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}
