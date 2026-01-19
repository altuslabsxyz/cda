package cmd

import (
	"github.com/spf13/cobra"
)

var extractCmd = &cobra.Command{
	Use:     "extract",
	Short:   "Extract data from CometBFT databases",
	Aliases: []string{"e"},
	Long: `The extract command provides subcommands for extracting data from
various CometBFT database files.

Available database types:
  - state-db: Extract blockchain state, validators, consensus params, and ABCI responses
  - tx-index-db: Extract transaction index data with height and event indexes`,
}

func init() {
	rootCmd.AddCommand(extractCmd)
}
