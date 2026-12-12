package utils

import (
	"encoding/json"

	"github.com/go-playground/validator/v10"
)

func DecodeJSON[T any](data []byte) (any, error) {
	var v T
	validate := validator.New()
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}

	return &v, validate.Struct(v)
}
