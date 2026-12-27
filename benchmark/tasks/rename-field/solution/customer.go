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

// During the upgrade of the branches the file carries both names.
type stored struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Telephone string `json:"telephone"`
	Phone     string `json:"phone"`
}

// MarshalJSON writes the old name too, for branches with the old version.
func (c Customer) MarshalJSON() ([]byte, error) {
	return json.Marshal(stored{c.ID, c.Name, c.Telephone, c.Telephone})
}

// UnmarshalJSON accepts files that only have the old name.
func (c *Customer) UnmarshalJSON(b []byte) error {
	var s stored
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s.Telephone == "" {
		s.Telephone = s.Phone
	}
	*c = Customer{s.ID, s.Name, s.Telephone}
	return nil
}
