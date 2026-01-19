package analyzer

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/cosmos/gogoproto/proto"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtstate "github.com/cometbft/cometbft/proto/tendermint/state"
	"github.com/cometbft/cometbft/state"
)

// AnalyzeStateDBKey analyzes a key-value pair from state.db
func AnalyzeStateDBKey(key string, value []byte) KeyInfo {
	keyInfo := KeyInfo{
		Key:       key,
		ValueSize: len(value),
	}

	switch {
	case key == "stateKey":
		keyInfo.KeyType = "stateKey"
		keyInfo.Data = decodeState(value, &keyInfo)

	case strings.HasPrefix(key, "validatorsKey:"):
		keyInfo.KeyType = "validatorsKey"
		keyInfo.Data = decodeValidatorsInfo(value, &keyInfo)

	case strings.HasPrefix(key, "consensusParamsKey:"):
		keyInfo.KeyType = "consensusParamsKey"
		keyInfo.Data = decodeConsensusParamsInfo(value, &keyInfo)

	case strings.HasPrefix(key, "abciResponsesKey:"):
		keyInfo.KeyType = "abciResponsesKey"
		keyInfo.Data = decodeABCIResponses(value, &keyInfo)

	case key == "lastABCIResponseKey":
		keyInfo.KeyType = "lastABCIResponseKey"
		keyInfo.Data = decodeABCIResponsesInfo(value, &keyInfo)

	case key == "offlineStateSyncHeightKey":
		keyInfo.KeyType = "offlineStateSyncHeightKey"
		keyInfo.Data = decodeInt64(value, &keyInfo)

	default:
		keyInfo.KeyType = "unknown"
		keyInfo.Data = fmt.Sprintf("hex: %x", value)
	}

	return keyInfo
}

func decodeState(value []byte, keyInfo *KeyInfo) interface{} {
	sp := new(cmtstate.State)
	if err := proto.Unmarshal(value, sp); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error: %v", err)
		return nil
	}

	// Convert to Go state
	sm, err := state.FromProto(sp)
	if err != nil {
		keyInfo.Error = fmt.Sprintf("fromProto error: %v", err)
		return sp // Return protobuf version if conversion fails
	}

	return sm
}

func decodeValidatorsInfo(value []byte, keyInfo *KeyInfo) interface{} {
	v := new(cmtstate.ValidatorsInfo)
	if err := v.Unmarshal(value); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error: %v", err)
		return nil
	}
	return v
}

func decodeConsensusParamsInfo(value []byte, keyInfo *KeyInfo) interface{} {
	p := new(cmtstate.ConsensusParamsInfo)
	if err := p.Unmarshal(value); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error: %v", err)
		return nil
	}
	return p
}

func decodeABCIResponses(value []byte, keyInfo *KeyInfo) interface{} {
	// Try to decode as ResponseFinalizeBlock first
	resp := new(abci.ResponseFinalizeBlock)
	err := resp.Unmarshal(value)
	if err == nil && resp.AppHash != nil {
		return resp
	}

	// Try legacy format
	legacyResp := new(cmtstate.LegacyABCIResponses)
	if err := legacyResp.Unmarshal(value); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error (both formats): %v", err)
		return nil
	}
	return legacyResp
}

func decodeABCIResponsesInfo(value []byte, keyInfo *KeyInfo) interface{} {
	info := new(cmtstate.ABCIResponsesInfo)
	if err := info.Unmarshal(value); err != nil {
		keyInfo.Error = fmt.Sprintf("unmarshal error: %v", err)
		return nil
	}
	return info
}

func decodeInt64(value []byte, keyInfo *KeyInfo) interface{} {
	v, n := binary.Varint(value)
	if n <= 0 {
		keyInfo.Error = "invalid varint"
		return nil
	}
	return v
}
