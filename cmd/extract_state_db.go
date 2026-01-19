package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/spf13/cobra"

	"github.com/altuslabsxyz/cda/analyzer"
)

var stateDBCmd = &cobra.Command{
	Use:     "state-db",
	Short:   "Extract and analyze data from state.db (alias: s)",
	Aliases: []string{"s"},
	Long: `Extract and analyze data from CometBFT state.db database.

This command reads all key-value pairs from state.db, decodes them, and exports
the data to human-readable JSON format. It extracts:
  - Current blockchain state
  - Validator sets at each height
  - Consensus parameters history
  - ABCI responses for each block
  - State sync information

The output includes:
  - Individual JSON files for each key type
  - Summary statistics with key distribution and sizes`,
	Example: `  # Extract state.db from default output directory
  cda extract state-db --db /path/to/data

  # Extract with custom output directory
  cda extract state-db --db /path/to/data --output ./analysis

  # Extract summary only (skip full dump to save memory)
  cda extract state-db --db /path/to/data --skip-full-dump`,
	RunE: extractStateDB,
}

var (
	stateDBPath         string
	stateDBOutput       string
	stateDBSkipFullDump bool
)

func init() {
	extractCmd.AddCommand(stateDBCmd)

	stateDBCmd.Flags().StringVarP(&stateDBPath, "db", "d", "", "Path to state.db directory (required)")
	stateDBCmd.Flags().StringVarP(&stateDBOutput, "output", "o", "./state_db_analysis", "Output directory for JSON files")
	stateDBCmd.Flags().BoolVar(&stateDBSkipFullDump, "skip-full-dump", false, "Skip full data dump to save memory (only generate summary)")

	stateDBCmd.MarkFlagRequired("db")
}

func extractStateDB(cmd *cobra.Command, args []string) error {
	// Create output directory
	if err := os.MkdirAll(stateDBOutput, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Open the database
	db, err := dbm.NewGoLevelDB("state", stateDBPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	fmt.Println("=== State.db Analysis ===")
	fmt.Printf("Database path: %s\n", stateDBPath)
	fmt.Printf("Output directory: %s\n", stateDBOutput)
	if stateDBSkipFullDump {
		fmt.Println("Mode: Summary only (skipping full dump)")
	}
	fmt.Println()

	// Initialize summary
	summary := analyzer.Summary{
		KeyTypeCount:     make(map[string]int),
		KeyTypeTotalSize: make(map[string]int64),
		KeysByType:       make(map[string][]string),
	}

	// Track largest keys with fixed size buffer
	largestKeys := make([]analyzer.KeySizeInfo, 0, 100)

	// Open stream writers for each key type
	streamWriters := make(map[string]*analyzer.StreamWriter)
	if !stateDBSkipFullDump {
		keyTypes := []string{"stateKey", "validatorsKey", "consensusParamsKey", "abciResponsesKey", "lastABCIResponseKey", "offlineStateSyncHeightKey", "unknown"}
		for _, keyType := range keyTypes {
			filename := filepath.Join(stateDBOutput, fmt.Sprintf("%s_dump.json", keyType))
			sw, err := analyzer.NewStreamWriter(filename)
			if err != nil {
				// Close any open writers
				for _, w := range streamWriters {
					w.Close()
				}
				return fmt.Errorf("creating stream writer for %s: %w", keyType, err)
			}
			streamWriters[keyType] = sw
		}
	}

	// Iterate through all keys with streaming
	iter, err := db.Iterator(nil, nil)
	if err != nil {
		return fmt.Errorf("creating iterator: %w", err)
	}
	defer iter.Close()

	count := 0
	for ; iter.Valid(); iter.Next() {
		key := string(iter.Key())
		value := iter.Value()
		valueSize := len(value)

		// Analyze key
		keyInfo := analyzer.AnalyzeStateDBKey(key, value)

		// Update summary
		summary.TotalKeys++
		summary.KeyTypeCount[keyInfo.KeyType]++
		summary.KeyTypeTotalSize[keyInfo.KeyType] += int64(valueSize)
		summary.KeysByType[keyInfo.KeyType] = append(summary.KeysByType[keyInfo.KeyType], key)

		// Track largest keys
		largestKeys = analyzer.InsertLargestKey(largestKeys, analyzer.KeySizeInfo{
			Key:     key,
			KeyType: keyInfo.KeyType,
			Size:    valueSize,
		}, 100)

		// Stream write to file if not skipping
		if !stateDBSkipFullDump {
			if sw, ok := streamWriters[keyInfo.KeyType]; ok {
				if err := sw.WriteItem(keyInfo); err != nil {
					fmt.Printf("Error writing item to stream: %v\n", err)
				}
			}
		}

		count++
		if count%10000 == 0 {
			fmt.Printf("Processed %d keys...\r", count)
		}
	}
	fmt.Printf("Processed %d keys total.\n\n", count)

	// Close all stream writers
	if !stateDBSkipFullDump {
		for keyType, sw := range streamWriters {
			if err := sw.Close(); err != nil {
				fmt.Printf("Error closing stream writer for %s: %v\n", keyType, err)
			} else {
				fmt.Printf("✓ Saved %s (%d entries) to: %s\n", keyType, sw.ItemCount, filepath.Join(stateDBOutput, fmt.Sprintf("%s_dump.json", keyType)))
			}
		}
		fmt.Println()
	}

	// Get top 10 largest keys
	summary.LargestKeys = largestKeys
	if len(summary.LargestKeys) > 10 {
		summary.LargestKeys = summary.LargestKeys[:10]
	}

	// Print summary to console
	analyzer.PrintSummary(summary)

	// Save summary JSON
	if err := analyzer.SaveSummary(summary, stateDBOutput); err != nil {
		return fmt.Errorf("saving summary: %w", err)
	}

	fmt.Printf("\n✓ Analysis complete. Results saved to: %s\n", stateDBOutput)
	return nil
}
