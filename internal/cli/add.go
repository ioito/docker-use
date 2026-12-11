package cli

import (
	"github.com/chiragagg5k/docker-use/internal/accounts"
	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	var username string
	var registry string
	var force bool
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a new account",
		Long: "Add a new account by running docker login into an isolated config.\n" +
			"Use --registry to log into a registry other than Docker Hub, e.g. ghcr.io.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := accounts.NewStore()
			if err != nil {
				return err
			}
			return store.Add(cmd.Context(), args[0], username, registry, force)
		},
	}
	cmd.Flags().StringVarP(&username, "username", "u", "", "Docker Hub username")
	cmd.Flags().StringVar(&registry, "registry", "", "Registry to log in to, e.g. ghcr.io (default: docker.io)")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Replace an existing account")
	_ = cmd.MarkFlagRequired("username")
	return cmd
}
