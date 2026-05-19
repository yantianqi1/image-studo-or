package util

import "encoding/json"

func JSONBytes(value any) ([]byte, error) {
	return json.Marshal(value)
}

func JSONString(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
