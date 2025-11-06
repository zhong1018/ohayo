package utils

import (
	jsoniter "github.com/json-iterator/go"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

func JsonMarshalToString(data interface{}) (string, error) {
	return json.MarshalToString(data)
}

func JsonUnmarshalFromString(data string, v interface{}) error {
	err := json.UnmarshalFromString(data, v)
	if err != nil {
		return nil
	}

	return nil
}

func JsonUnmarshal(data []byte, v interface{}) error {
	err := json.Unmarshal(data, v)
	if err != nil {
		return nil
	}

	return nil
}

func JSONEncode(data interface{}) string {
	jsonStr, _ := JsonMarshalToString(data)
	return jsonStr
}

func JSONDecode(json string, data interface{}) {
	_ = JsonUnmarshalFromString(json, data)
}
