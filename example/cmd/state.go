package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/actions/shell"
	"github.com/spf13/cobra"
)

var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "state example",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	rootCmd.AddCommand(stateCmd)

	stateCmd.Flags().String("aliases", "", "ActionAliases()")
	stateCmd.Flags().String("builtins", "", "ActionBuiltins()")
	stateCmd.Flags().String("functions", "", "ActionFunctions(false)")
	stateCmd.Flags().String("jobs", "", "ActionJobSpecs()")
	stateCmd.Flags().String("variables", "", "ActionVariables()")

	carapace.Gen(stateCmd).FlagCompletion(carapace.ActionMap{
		"aliases":   shell.ActionAliases(),
		"builtins":  shell.ActionBuiltins(),
		"functions": shell.ActionFunctions(false),
		"jobs":      shell.ActionJobSpecs(),
		"variables": shell.ActionVariables(),
	})
}
