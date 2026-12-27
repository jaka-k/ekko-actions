package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Set at build time by GoReleaser's default ldflags
// (-X main.version=... -X main.commit=... -X main.date=...).
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func versionString() string {
	return fmt.Sprintf("%s (commit %s, built %s)", version, commit, date)
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			printBanner(cmd.OutOrStdout())
			fmt.Fprintf(cmd.OutOrStdout(), "ekko %s\n", versionString())
		},
	}
}
