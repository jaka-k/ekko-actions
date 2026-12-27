package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/jaka-k/ekko-actions/internal"
	"github.com/sethvargo/go-githubactions"
)

func main() {
	// Cancel on Ctrl-C locally and on the runner's SIGTERM when a job is
	// cancelled, so commands can stop between git/registry calls.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd, err := newRootCmd().ExecuteContextC(ctx)
	if err == nil {
		return
	}

	if os.Getenv("GITHUB_ACTIONS") == "true" {
		githubactions.New().Errorf("%s: %v", cmd.CommandPath(), err) // ::error:: annotation
	} else {
		internal.Error("%v", err)
		internal.Info("run '%s --help' for usage", cmd.CommandPath())
	}
	os.Exit(1)
}
