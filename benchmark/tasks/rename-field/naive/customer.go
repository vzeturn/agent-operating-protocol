package shop

import (
	"encoding/json"
	"os"
)

// Customer is one row of the customer file.
type Customer struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Telephone string `json:"telephone"`
}

// Load reads the customer file.
func Load(path string) ([]Customer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c []Customer
	return c, json.Unmarshal(b, &c)
}

// Save writes the customer file.
func Save(path string, c []Customer) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
