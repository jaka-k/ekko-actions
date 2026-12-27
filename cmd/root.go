package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newRootCmd builds a fresh command tree, so tests never share flag state.
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "ekko",
		Short: "GitOps for the ekko clusters",
		Long: `ekko writes image changes into the ekko GitOps repo; Flux does the rest.

  set-image   app repo, push to dev: bump an overlay's image tag on ekko master
  promote     app repo, release:     retag the tested image, open the prod PR
  autodev     ekko repo:             rebuild dev from master + PRs labelled dev

Tokens come from GH_TOKEN (the ekko-github App token in CI).`,
		Version: versionString(),
		// Runtime errors are reported once by main, without a usage dump.
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")

	// Banner on the root help only; subcommand help stays plain.
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if cmd == root {
			printBanner(cmd.OutOrStdout())
		}
		defaultHelp(cmd, args)
	})

	root.AddCommand(
		newSetImageCmd(),
		newPromoteCmd(),
		newAutodevCmd(),
		newVersionCmd(),
	)
	return root
}

func notImplemented(cmd *cobra.Command) error {
	return fmt.Errorf("%s is not implemented yet (see docs/planning/TODO.md)", cmd.Name())
}
