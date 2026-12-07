package config

import (
	"encoding/json"

	"github.com/aialok/lakhua/libs/go/data"
)

type LocationDetails struct {
	City     string  `json:"city"`
	State    string  `json:"state"`
	District *string `json:"district,omitempty"`
	Pincode  *string `json:"pincode,omitempty"`
}

type ReverseGeoStore map[string]LocationDetails

func ReadReverseGeoStore(resolution int) ReverseGeoStore {
	raw, err := data.FS.ReadFile(DataFileName(resolution))
	if err != nil {
		return ReverseGeoStore{}
	}

	store := ReverseGeoStore{}
	if err := json.Unmarshal(raw, &store); err != nil {
		return ReverseGeoStore{}
	}
	return store
}
