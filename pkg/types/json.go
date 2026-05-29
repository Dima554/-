package types

import (
	"database/sql/driver"
	"encoding/json"
)

type JSONStringMap map[string]interface{}

func (v JSONStringMap) Value() (driver.Value, error) {
	if v == nil || len(v) == 0 {
		return []byte("{}"), nil
	}

	return json.Marshal(v)
}

func (v *JSONStringMap) Scan(src interface{}) error {
	source := GetSourceAsBytes(src)
	if source == nil {
		*v = JSONStringMap{}
		return nil
	}

	return json.Unmarshal(source, v)
}

func GetSourceAsBytes(src interface{}) []byte {
	// let's support string and []byte
	switch src.(type) {
	case string:
		return []byte(src.(string))
	case []byte:
		return src.([]byte)
	default:
		return nil
	}
}
