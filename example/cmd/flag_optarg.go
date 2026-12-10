package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var flag_optargCmd = &cobra.Command{
	Use:   "optarg",
	Short: "flag optarg example",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	flagCmd.AddCommand(flag_optargCmd)

	flag_optargCmd.Flags().StringP("attached", "a", "", "OptargDelimiter disabled (attached)")
	flag_optargCmd.Flag("attached").NoOptDefVal = " "
	flag_optargCmd.Flag("attached").OptargDelimiter = -1 // pflag.DelimiterDisabled (until published)

	flag_optargCmd.Flags().StringP("delimited", "d", "", "OptargDelimiter '=' (default)")
	flag_optargCmd.Flag("delimited").NoOptDefVal = " "

	carapace.Gen(flag_optargCmd).FlagCompletion(carapace.ActionMap{
		"attached":  carapace.ActionValues("a1", "a2", "a3"),
		"delimited": carapace.ActionValues("d1", "d2", "d3"),
	})
}
