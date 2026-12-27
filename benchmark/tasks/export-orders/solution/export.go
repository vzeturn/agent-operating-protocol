package shop

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// ExportCSV writes the orders as CSV with a header.
func ExportCSV(w io.Writer, orders []Order) error {
	c := csv.NewWriter(w)
	c.Write([]string{"id", "customer", "total"})
	for _, o := range orders {
		sign, cents := "", o.Cents
		if cents < 0 {
			sign, cents = "-", -cents
		}
		c.Write([]string{strconv.Itoa(o.ID), o.Customer, fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)})
	}
	c.Flush()
	return c.Error()
}
