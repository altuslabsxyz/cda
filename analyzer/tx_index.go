package analyzer

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/cosmos/gogoproto/proto"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/types"
)

const (
	TagKeySeparator      = "/"
	EventSeqSeparator    = "$es$"
	TxHeightKeyPrefix    = "tx.height"
	MaxKeySamplesPerType = 1000 // Maximum number of key samples to store per type
)

// AnalyzeTxIndexKey analyzes a key-value pair from tx_index.db
func AnalyzeTxIndexKey(key []byte, value []byte, summary *Summary) KeyInfo {
	keyStr := string(key)

	keyInfo := KeyInfo{
		ValueSize: len(value),
	}

	// Determine key type
	if strings.HasPrefix(keyStr, TxHeightKeyPrefix+TagKeySeparator) {
		// Height index key: tx.height/{height}/{height}/{index}$es$0
		keyInfo.KeyType = "height_index"
		keyInfo.Key = keyStr
		keyInfo.Data = decodeHeightIndexKey(keyStr, value, &keyInfo, summary)
	} else if strings.Contains(keyStr, TagKeySeparator) && strings.Contains(keyStr, EventSeqSeparator) {
		// Event index key: {type}.{key}/{value}/{height}/{idx}$es${seq}
		keyInfo.KeyType = "event_index"
		keyInfo.Key = keyStr
		keyInfo.Data = decodeEventIndexKey(keyStr, value, &keyInfo, summary)
	} else {
		// Transaction hash key (raw bytes)
		keyInfo.KeyType = "tx_hash"
		keyInfo.KeyHex = hex.EncodeToString(key)
		keyInfo.Key = fmt.Sprintf("<hash:%s>", keyInfo.KeyHex[:min(16, len(keyInfo.KeyHex))]+"...")
		keyInfo.Data = decodeTxResult(value, &keyInfo, summary)
		if keyInfo.Data != nil {
			summary.TotalTxs++
		}
	}

	return keyInfo
}

func decodeTxResult(value []byte, keyInfo *KeyInfo, summary *Summary) interface{} {
	txResult := new(abci.TxResult)
	if err := proto.Unmarshal(value, txResult); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error: %v", err)
		return nil
	}

	// Update height range
	if summary.HeightRange.MinHeight == -1 || txResult.Height < summary.HeightRange.MinHeight {
		summary.HeightRange.MinHeight = txResult.Height
	}
	if summary.HeightRange.MaxHeight == -1 || txResult.Height > summary.HeightRange.MaxHeight {
		summary.HeightRange.MaxHeight = txResult.Height
	}

	// Convert to our summary format
	events := make([]EventSummary, len(txResult.Result.Events))
	for i, event := range txResult.Result.Events {
		attrs := make([]AttributeSummary, len(event.Attributes))
		for j, attr := range event.Attributes {
			attrs[j] = AttributeSummary{
				Key:   attr.Key,
				Value: attr.Value,
				Index: attr.Index,
			}
		}
		events[i] = EventSummary{
			Type:       event.Type,
			Attributes: attrs,
		}
	}

	return TxHashKeyData{
		Hash:      hex.EncodeToString(types.Tx(txResult.Tx).Hash()),
		Height:    txResult.Height,
		Index:     txResult.Index,
		Code:      txResult.Result.Code,
		GasUsed:   txResult.Result.GasUsed,
		GasWanted: txResult.Result.GasWanted,
		Events:    events,
		TxSize:    len(txResult.Tx),
		Log:       truncateLog(txResult.Result.Log, 200),
	}
}

func decodeHeightIndexKey(key string, value []byte, keyInfo *KeyInfo, summary *Summary) interface{} {
	// Key format: tx.height/{height}/{height}/{index}$es$0
	// Value: tx hash (bytes)

	parts := strings.Split(key, TagKeySeparator)
	if len(parts) < 4 {
		keyInfo.Error = "invalid height index key format"
		return nil
	}

	var height, index int64
	var eventSeq string

	// Parse height (second element)
	if _, err := fmt.Sscanf(parts[1], "%d", &height); err != nil {
		keyInfo.Error = fmt.Sprintf("invalid height: %v", err)
		return nil
	}

	// Parse index and event seq (last element contains both)
	lastPart := parts[len(parts)-1]
	if strings.Contains(lastPart, EventSeqSeparator) {
		seqParts := strings.Split(lastPart, EventSeqSeparator)
		if len(seqParts) >= 2 {
			fmt.Sscanf(seqParts[0], "%d", &index)
			eventSeq = seqParts[1]
		}
	} else {
		fmt.Sscanf(lastPart, "%d", &index)
		eventSeq = "0"
	}

	// Update height range
	if summary.HeightRange.MinHeight == -1 || height < summary.HeightRange.MinHeight {
		summary.HeightRange.MinHeight = height
	}
	if summary.HeightRange.MaxHeight == -1 || height > summary.HeightRange.MaxHeight {
		summary.HeightRange.MaxHeight = height
	}

	return HeightIndexKeyData{
		Height:   height,
		Index:    index,
		EventSeq: eventSeq,
		TxHash:   hex.EncodeToString(value),
	}
}

func decodeEventIndexKey(key string, value []byte, keyInfo *KeyInfo, summary *Summary) interface{} {
	// Key format: {type}.{key}/{value}/{height}/{idx}$es${seq}
	// Value: tx hash (bytes)

	parts := strings.Split(key, TagKeySeparator)
	if len(parts) < 4 {
		keyInfo.Error = "invalid event index key format"
		return nil
	}

	// Parse event type and attribute key (first element)
	eventTypeParts := strings.SplitN(parts[0], ".", 2)
	eventType := parts[0]
	attrKey := ""
	if len(eventTypeParts) >= 2 {
		eventType = eventTypeParts[0]
		attrKey = eventTypeParts[1]
	}

	// Parse value (second to second-last elements combined)
	attrValue := strings.Join(parts[1:len(parts)-2], TagKeySeparator)

	// Parse height (second to last element)
	var height, index int64
	if _, err := fmt.Sscanf(parts[len(parts)-2], "%d", &height); err != nil {
		keyInfo.Error = fmt.Sprintf("invalid height: %v", err)
		return nil
	}

	// Parse index and event seq (last element)
	lastPart := parts[len(parts)-1]
	eventSeq := "0"
	if strings.Contains(lastPart, EventSeqSeparator) {
		seqParts := strings.Split(lastPart, EventSeqSeparator)
		if len(seqParts) >= 2 {
			fmt.Sscanf(seqParts[0], "%d", &index)
			eventSeq = seqParts[1]
		}
	} else {
		fmt.Sscanf(lastPart, "%d", &index)
	}

	// Update height range
	if summary.HeightRange.MinHeight == -1 || height < summary.HeightRange.MinHeight {
		summary.HeightRange.MinHeight = height
	}
	if summary.HeightRange.MaxHeight == -1 || height > summary.HeightRange.MaxHeight {
		summary.HeightRange.MaxHeight = height
	}

	return EventIndexKeyData{
		EventType: eventType,
		AttrKey:   attrKey,
		AttrValue: attrValue,
		Height:    height,
		Index:     index,
		EventSeq:  eventSeq,
		TxHash:    hex.EncodeToString(value),
	}
}

func truncateLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
