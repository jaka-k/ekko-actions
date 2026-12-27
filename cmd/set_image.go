package main

import (
	"github.com/spf13/cobra"
)

type setImageOptions struct {
	env     string
	image   string
	overlay string
	repo    string
	branch  string
}

func newSetImageCmd() *cobra.Command {
	o := setImageOptions{}
	cmd := &cobra.Command{
		Use:   "set-image",
		Short: "Set an image tag in an ekko overlay and push it to ekko master",
		Long: `Changes images[].newTag for the matching image in an ekko overlay
(default apps/<env>/kustomization.yaml), then commits and pushes to ekko master.
An unchanged tag is a no-op.`,
		Example: `  ekko set-image --env dev --image ghcr.io/jaka-k/multiagent-rag-system/frontend:abc1234-dev`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notImplemented(cmd)
		},
	}

	f := cmd.Flags()
	f.StringVar(&o.env, "env", "", "target environment overlay, e.g. dev")
	f.StringVar(&o.image, "image", "", "image reference with tag, e.g. ghcr.io/org/app:abc1234-dev")
	f.StringVar(&o.overlay, "overlay", "", "overlay path in ekko (default apps/<env>/kustomization.yaml)")
	f.StringVar(&o.repo, "repo", "jaka-k/ekko", "GitOps repository")
	f.StringVar(&o.branch, "branch", "master", "branch to commit to; never dev, autodev rebuilds it")
	_ = cmd.MarkFlagRequired("env")
	_ = cmd.MarkFlagRequired("image")
	return cmd
}
