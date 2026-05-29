package helpers

import (
	"bytes"
	"encoding/json"
	"github.com/skakunma/FishermanTrail/pkg/types"
)

func MakeToMap(payload interface{}) (types.JSONStringMap, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	data = bytes.ReplaceAll(data, []byte{0x00}, []byte{})
	var result = make(types.JSONStringMap)

	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}
