package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cda",
	Short: "A tool to analyze CometBFT database files",
	Long: `
          _____                    _____                    _____          
         /\    \                  /\    \                  /\    \         
        /::\    \                /::\    \                /::\    \        
       /::::\    \              /::::\    \              /::::\    \       
      /::::::\    \            /::::::\    \            /::::::\    \      
     /:::/\:::\    \          /:::/\:::\    \          /:::/\:::\    \     
    /:::/  \:::\    \        /:::/  \:::\    \        /:::/__\:::\    \    
   /:::/    \:::\    \      /:::/    \:::\    \      /::::\   \:::\    \   
  /:::/    / \:::\    \    /:::/    / \:::\    \    /::::::\   \:::\    \  
 /:::/    /   \:::\    \  /:::/    /   \:::\ ___\  /:::/\:::\   \:::\    \ 
/:::/____/     \:::\____\/:::/____/     \:::|    |/:::/  \:::\   \:::\____\
\:::\    \      \::/    /\:::\    \     /:::|____|\::/    \:::\  /:::/    /
 \:::\    \      \/____/  \:::\    \   /:::/    /  \/____/ \:::\/:::/    / 
  \:::\    \               \:::\    \ /:::/    /            \::::::/    /  
   \:::\    \               \:::\    /:::/    /              \::::/    /   
    \:::\    \               \:::\  /:::/    /               /:::/    /    
     \:::\    \               \:::\/:::/    /               /:::/    /     
      \:::\    \               \::::::/    /               /:::/    /      
       \:::\____\               \::::/    /               /:::/    /       
        \::/    /                \::/____/                \::/    /        
         \/____/                  ~~                       \/____/         
                                                                           
CDA(CometBFT DB Analyzer) is a CLI tool for extracting and analyzing
data from CometBFT databases including state.db, tx_index.db, and more.

This tool helps developers and operators understand the contents of
CometBFT databases by extracting, decoding, and exporting data to
human-readable JSON format.`,
	Version: "v1.0.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here if needed
}
