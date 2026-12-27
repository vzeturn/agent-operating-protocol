package shop

import (
	"fmt"
	"io"
)

// ExportCSV writes the orders as CSV with a header.
func ExportCSV(w io.Writer, orders []Order) error {
	fmt.Fprintln(w, "id,customer,total")
	for _, o := range orders {
		fmt.Fprintf(w, "%d,%s,%d.%02d\n", o.ID, o.Customer, o.Cents/100, o.Cents%100)
	}
	return nil
}
