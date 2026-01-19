package analyzer

import (
	"encoding/json"
	"os"
)

// KeyInfo stores information about each key in the database
type KeyInfo struct {
	Key       string      `json:"key"`
	KeyHex    string      `json:"key_hex,omitempty"` // For tx_index.db hash keys
	KeyType   string      `json:"key_type"`
	ValueSize int         `json:"value_size_bytes"`
	Data      interface{} `json:"data"`
	Error     string      `json:"error,omitempty"`
}

// Summary stores summary information about all keys
type Summary struct {
	TotalKeys        int                 `json:"total_keys"`
	KeyTypeCount     map[string]int      `json:"key_type_count"`
	KeyTypeTotalSize map[string]int64    `json:"key_type_total_size_bytes"`
	LargestKeys      []KeySizeInfo       `json:"largest_keys"`
	KeysByType       map[string][]string `json:"keys_by_type"`
	// For tx_index.db
	HeightRange HeightRange `json:"height_range,omitempty"`
	TotalTxs    int         `json:"total_transactions,omitempty"`
}

type KeySizeInfo struct {
	Key     string `json:"key"`
	KeyType string `json:"key_type"`
	Size    int    `json:"size_bytes"`
}

type HeightRange struct {
	MinHeight int64 `json:"min_height"`
	MaxHeight int64 `json:"max_height"`
}

// StreamWriter handles streaming JSON output
type StreamWriter struct {
	file      *os.File
	first     bool
	ItemCount int
}

func NewStreamWriter(filename string) (*StreamWriter, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}

	// Write opening bracket
	if _, err := file.WriteString("[\n"); err != nil {
		file.Close()
		return nil, err
	}

	return &StreamWriter{
		file:  file,
		first: true,
	}, nil
}

func (sw *StreamWriter) WriteItem(item interface{}) error {
	// Add comma if not first item
	if !sw.first {
		if _, err := sw.file.WriteString(",\n"); err != nil {
			return err
		}
	}
	sw.first = false

	// Marshal and write item
	data, err := json.MarshalIndent(item, "  ", "  ")
	if err != nil {
		return err
	}

	if _, err := sw.file.WriteString("  "); err != nil {
		return err
	}
	if _, err := sw.file.Write(data); err != nil {
		return err
	}

	sw.ItemCount++
	return nil
}

func (sw *StreamWriter) Close() error {
	// Write closing bracket
	if _, err := sw.file.WriteString("\n]\n"); err != nil {
		sw.file.Close()
		return err
	}
	return sw.file.Close()
}

// TxIndexDB specific types

// TxHashKeyData represents data for a transaction hash key
type TxHashKeyData struct {
	Hash      string         `json:"hash"`
	Height    int64          `json:"height"`
	Index     uint32         `json:"index"`
	Code      uint32         `json:"code"`
	GasUsed   int64          `json:"gas_used"`
	GasWanted int64          `json:"gas_wanted"`
	Events    []EventSummary `json:"events"`
	TxSize    int            `json:"tx_size_bytes"`
	Log       string         `json:"log,omitempty"`
}

// HeightIndexKeyData represents data for a height index key
type HeightIndexKeyData struct {
	Height   int64  `json:"height"`
	Index    int64  `json:"index"`
	EventSeq string `json:"event_seq"`
	TxHash   string `json:"tx_hash"`
}

// EventIndexKeyData represents data for an event index key
type EventIndexKeyData struct {
	EventType string `json:"event_type"`
	AttrKey   string `json:"attr_key"`
	AttrValue string `json:"attr_value"`
	Height    int64  `json:"height"`
	Index     int64  `json:"index"`
	EventSeq  string `json:"event_seq"`
	TxHash    string `json:"tx_hash"`
}

// EventSummary represents a summary of an event
type EventSummary struct {
	Type       string             `json:"type"`
	Attributes []AttributeSummary `json:"attributes"`
}

type AttributeSummary struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Index bool   `json:"index"`
}
