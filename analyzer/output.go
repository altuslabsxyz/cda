package analyzer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// InsertLargestKey maintains a sorted list of largest keys with fixed maximum size
func InsertLargestKey(keys []KeySizeInfo, newKey KeySizeInfo, maxSize int) []KeySizeInfo {
	// If list is not full, just append and sort
	if len(keys) < maxSize {
		keys = append(keys, newKey)
		sort.Slice(keys, func(i, j int) bool {
			return keys[i].Size > keys[j].Size
		})
		return keys
	}

	// If new key is larger than smallest in list, replace it
	if newKey.Size > keys[len(keys)-1].Size {
		keys[len(keys)-1] = newKey
		sort.Slice(keys, func(i, j int) bool {
			return keys[i].Size > keys[j].Size
		})
	}

	return keys
}

// PrintSummary prints a formatted summary to the console
func PrintSummary(summary Summary) {
	fmt.Println("=== SUMMARY ===\n")
	fmt.Printf("Total Keys: %d\n", summary.TotalKeys)
	if summary.TotalTxs > 0 {
		fmt.Printf("Total Transactions: %d\n", summary.TotalTxs)
	}
	if summary.HeightRange.MinHeight != -1 {
		fmt.Printf("Height Range: %d - %d\n", summary.HeightRange.MinHeight, summary.HeightRange.MaxHeight)
	}
	fmt.Println()

	fmt.Println("Key Type Distribution:")
	for keyType, count := range summary.KeyTypeCount {
		totalSize := summary.KeyTypeTotalSize[keyType]
		avgSize := float64(totalSize) / float64(count)
		fmt.Printf("  %-25s: %6d keys | Total: %10d bytes | Avg: %8.1f bytes\n",
			keyType, count, totalSize, avgSize)
	}

	fmt.Println("\nLargest Keys (Top 10):")
	for i, k := range summary.LargestKeys {
		if i >= 10 {
			break
		}
		fmt.Printf("  %2d. %-60s | Type: %-20s | Size: %10d bytes\n",
			i+1, truncateString(k.Key, 60), k.KeyType, k.Size)
	}

	// For tx_index.db, show key samples instead of all keys
	if summary.TotalTxs > 0 {
		fmt.Println("\nKeys by Type (samples):")
		for keyType, keys := range summary.KeysByType {
			totalCount := summary.KeyTypeCount[keyType]
			fmt.Printf("  %-25s: %d keys (showing %d samples)\n", keyType, totalCount, len(keys))
			if len(keys) <= 3 {
				for _, key := range keys {
					fmt.Printf("    - %s\n", truncateString(key, 100))
				}
			} else {
				for _, key := range keys[:3] {
					fmt.Printf("    - %s\n", truncateString(key, 100))
				}
				fmt.Printf("    ... and %d more samples\n", len(keys)-3)
			}
		}
	} else {
		// For state.db, show all keys or limited list
		fmt.Println("\nKeys by Type:")
		for keyType, keys := range summary.KeysByType {
			fmt.Printf("  %-25s: %d keys\n", keyType, len(keys))
			if len(keys) <= 5 {
				for _, key := range keys {
					fmt.Printf("    - %s\n", key)
				}
			} else {
				for _, key := range keys[:3] {
					fmt.Printf("    - %s\n", key)
				}
				fmt.Printf("    ... and %d more\n", len(keys)-3)
			}
		}
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// SaveSummary saves the summary to a JSON file
func SaveSummary(summary Summary, outputDir string) error {
	filename := filepath.Join(outputDir, "summary.json")
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling summary: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("writing summary file: %w", err)
	}

	fmt.Printf("✓ Saved summary to: %s\n", filename)
	return nil
}
