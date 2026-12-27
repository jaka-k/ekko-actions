package main

import (
	"github.com/spf13/cobra"
)

type promoteOptions struct {
	image   string
	from    string
	to      string
	overlay string
	repo    string
	base    string
}

func newPromoteCmd() *cobra.Command {
	o := promoteOptions{}
	cmd := &cobra.Command{
		Use:   "promote",
		Short: "Retag a tested image as a release and open the prod PR on ekko",
		Long: `Checks that <image>:<from> exists in the registry, retags it as <image>:<to>
server-side (no rebuild), and opens a PR on ekko changing the prod overlay.
Merging that PR is the promotion.`,
		Example: `  ekko promote --image ghcr.io/jaka-k/multiagent-rag-system/frontend --from abc1234 --to v1.2.0`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notImplemented(cmd)
		},
	}

	f := cmd.Flags()
	f.StringVar(&o.image, "image", "", "image repository without tag, e.g. ghcr.io/org/app")
	f.StringVar(&o.from, "from", "", "existing tag to promote, e.g. abc1234")
	f.StringVar(&o.to, "to", "", "release tag to create, e.g. v1.2.0")
	f.StringVar(&o.overlay, "overlay", "apps/prod/kustomization.yaml", "prod overlay path in ekko")
	f.StringVar(&o.repo, "repo", "jaka-k/ekko", "GitOps repository")
	f.StringVar(&o.base, "base", "master", "branch the PR targets")
	_ = cmd.MarkFlagRequired("image")
	_ = cmd.MarkFlagRequired("from")
	_ = cmd.MarkFlagRequired("to")
	return cmd
}
