package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chiragagg5k/docker-use/internal/accounts"
	"github.com/spf13/cobra"
)

func newWhoamiCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show current account",
		RunE: func(cmd *cobra.Command, args []string) error {
			config := os.Getenv("DOCKER_CONFIG")
			if config == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "DOCKER_CONFIG is not set.")
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "DOCKER_CONFIG=%s\n", config)

			store, err := accounts.NewStore()
			if err != nil {
				return err
			}
			acc, err := accounts.CurrentFromEnv(store)
			if err != nil {
				return err
			}
			if acc == "" {
				acc = "unknown"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Account: %s\n", acc)

			registry := ""
			if acc != "unknown" {
				registry, err = store.Registry(acc)
				if err != nil {
					return err
				}
				registryLabel := registry
				if registryLabel == "" {
					registryLabel = "docker.io"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Registry: %s\n", registryLabel)
			}
			label := userLabel(registry)

			configPath := filepath.Join(config, "config.json")
			user, err := accounts.RegistryUsername(configPath, registry)
			if err != nil {
				if os.IsNotExist(err) {
					fmt.Fprintf(cmd.OutOrStdout(), "%s: not logged in\n", label)
					return nil
				}
				return err
			}
			if user == "" {
				if acc != "unknown" {
					user, err = store.Username(acc)
					if err != nil {
						return err
					}
				}
			}
			if user == "" {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: not logged in\n", label)
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", label, user)
			return nil
		},
	}
}

// userLabel returns the label used for the logged-in user line in whoami.
func userLabel(registry string) string {
	if accounts.IsDockerHub(registry) {
		return "Docker Hub user"
	}
	return "Registry user"
}
