package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

// An agent is one app (Fulla, GoodHype): its subagents, runs, keys and
// isolation. `nornsctl subagents` manages the units inside one.
var appsCmd = &cobra.Command{
	Use:   "agents",
	Short: "List agents (apps); see subagents for the units inside one",
}

var appsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agents",
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := newClient().Get("/agents")
		if err != nil {
			return err
		}
		var resp struct {
			Data []struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
				Slug string `json:"slug"`
			} `json:"data"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("parsing response: %w", err)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tSLUG\tNAME")
		for _, a := range resp.Data {
			fmt.Fprintf(w, "%d\t%s\t%s\n", a.ID, a.Slug, a.Name)
		}
		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(appsCmd)
	appsCmd.AddCommand(appsListCmd)
}
