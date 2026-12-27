package main

import (
	"github.com/spf13/cobra"
)

type autodevOptions struct {
	label  string
	base   string
	branch string
	repo   string
}

func newAutodevCmd() *cobra.Command {
	o := autodevOptions{}
	cmd := &cobra.Command{
		Use:   "autodev",
		Short: "Rebuild the dev branch from master plus every PR labelled dev",
		Long: `Resets <branch> to <base>, merges every open PR carrying <label> oldest-first,
skips the ones that conflict, and force-pushes with a lease. With no labelled
PRs, <branch> is reset to <base>.`,
		Example: `  ekko autodev --label dev --base master --branch dev`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notImplemented(cmd)
		},
	}

	f := cmd.Flags()
	f.StringVar(&o.label, "label", "dev", "PR label that opts a PR into the branch")
	f.StringVar(&o.base, "base", "master", "branch to start from")
	f.StringVar(&o.branch, "branch", "dev", "integration branch to rebuild")
	f.StringVar(&o.repo, "repo", "jaka-k/ekko", "repository to rebuild")
	return cmd
}
