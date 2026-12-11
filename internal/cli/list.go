package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/chiragagg5k/docker-use/internal/accounts"
	"github.com/spf13/cobra"
)

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List accounts",
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := accounts.NewStore()
			if err != nil {
				return err
			}
			accs, err := store.List()
			if err != nil {
				return err
			}
			if len(accs) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No accounts found.")
				return nil
			}
			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			for _, a := range accs {
				registry := a.Registry
				if registry == "" {
					registry = "docker.io"
				}
				fmt.Fprintf(w, "%s\t%s\n", a.Name, registry)
			}
			return w.Flush()
		},
	}
}
