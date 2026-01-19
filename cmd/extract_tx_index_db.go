package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/spf13/cobra"

	"github.com/altuslabsxyz/cda/analyzer"
)

var txIndexDBCmd = &cobra.Command{
	Use:     "tx-index-db",
	Short:   "Extract and analyze data from tx_index.db (alias: ti)",
	Aliases: []string{"ti"},
	Long: `Extract and analyze data from CometBFT tx_index.db database.

This command reads all key-value pairs from tx_index.db, decodes them, and exports
the data to human-readable JSON format. It extracts:
  - Transaction results with hash, height, and execution details
  - Height-based transaction indexes
  - Event-based transaction indexes for querying

The output includes:
  - Individual JSON files for each key type
  - Summary statistics with key distribution, sizes, and height range
  - Transaction count and event index information`,
	Example: `  # Extract tx_index.db from default output directory
  cda extract tx-index --db /path/to/data

  # Extract with custom output directory
  cda extract tx-index --db /path/to/data --output ./analysis

  # Extract summary only (skip full dump to save memory)
  cda extract tx-index --db /path/to/data --skip-full-dump`,
	RunE: extractTxIndexDB,
}

var (
	txIndexDBPath         string
	txIndexDBOutput       string
	txIndexDBSkipFullDump bool
)

func init() {
	extractCmd.AddCommand(txIndexDBCmd)

	txIndexDBCmd.Flags().StringVarP(&txIndexDBPath, "db", "d", "", "Path to tx_index.db directory (required)")
	txIndexDBCmd.Flags().StringVarP(&txIndexDBOutput, "output", "o", "./tx_index_db_analysis", "Output directory for JSON files")
	txIndexDBCmd.Flags().BoolVar(&txIndexDBSkipFullDump, "skip-full-dump", false, "Skip full data dump to save memory (only generate summary)")

	txIndexDBCmd.MarkFlagRequired("db")
}

func extractTxIndexDB(cmd *cobra.Command, args []string) error {
	// Create output directory
	if err := os.MkdirAll(txIndexDBOutput, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Open the database
	db, err := dbm.NewGoLevelDB("tx_index", txIndexDBPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	fmt.Println("=== tx_index.db Analysis ===")
	fmt.Printf("Database path: %s\n", txIndexDBPath)
	fmt.Printf("Output directory: %s\n", txIndexDBOutput)
	if txIndexDBSkipFullDump {
		fmt.Println("Mode: Summary only (skipping full dump)")
	}
	fmt.Println()

	// Initialize summary
	summary := analyzer.Summary{
		KeyTypeCount:     make(map[string]int),
		KeyTypeTotalSize: make(map[string]int64),
		KeysByType:       make(map[string][]string),
		HeightRange: analyzer.HeightRange{
			MinHeight: -1,
			MaxHeight: -1,
		},
	}

	// Track largest keys with fixed size buffer
	largestKeys := make([]analyzer.KeySizeInfo, 0, 100)

	// Open stream writers for each key type
	streamWriters := make(map[string]*analyzer.StreamWriter)
	if !txIndexDBSkipFullDump {
		keyTypes := []string{"tx_hash", "height_index", "event_index"}
		for _, keyType := range keyTypes {
			filename := filepath.Join(txIndexDBOutput, fmt.Sprintf("%s_dump.json", keyType))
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
		key := iter.Key()
		value := iter.Value()
		valueSize := len(value)

		// Analyze key
		keyInfo := analyzer.AnalyzeTxIndexKey(key, value, &summary)

		// Update summary
		summary.TotalKeys++
		summary.KeyTypeCount[keyInfo.KeyType]++
		summary.KeyTypeTotalSize[keyInfo.KeyType] += int64(valueSize)

		// Store key representation based on type (limited samples to prevent OOM)
		keyStr := keyInfo.Key
		if keyInfo.KeyType == "tx_hash" {
			keyStr = keyInfo.KeyHex
		}
		// Only store up to MaxKeySamplesPerType samples per key type
		if len(summary.KeysByType[keyInfo.KeyType]) < analyzer.MaxKeySamplesPerType {
			summary.KeysByType[keyInfo.KeyType] = append(summary.KeysByType[keyInfo.KeyType], keyStr)
		}

		// Track largest keys
		largestKeys = analyzer.InsertLargestKey(largestKeys, analyzer.KeySizeInfo{
			Key:     keyStr,
			KeyType: keyInfo.KeyType,
			Size:    valueSize,
		}, 100)

		// Stream write to file if not skipping
		if !txIndexDBSkipFullDump {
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
	if !txIndexDBSkipFullDump {
		for keyType, sw := range streamWriters {
			if err := sw.Close(); err != nil {
				fmt.Printf("Error closing stream writer for %s: %v\n", keyType, err)
			} else {
				fmt.Printf("✓ Saved %s (%d entries) to: %s\n", keyType, sw.ItemCount, filepath.Join(txIndexDBOutput, fmt.Sprintf("%s_dump.json", keyType)))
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
	if err := analyzer.SaveSummary(summary, txIndexDBOutput); err != nil {
		return fmt.Errorf("saving summary: %w", err)
	}

	fmt.Printf("\n✓ Analysis complete. Results saved to: %s\n", txIndexDBOutput)
	return nil
}
