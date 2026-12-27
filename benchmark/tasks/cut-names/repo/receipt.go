package shop

import "fmt"

const receiptWidth = 12

// ReceiptLine prints one article with its price on a receipt.
func ReceiptLine(article string, cents int) string {
	if len(article) > receiptWidth {
		article = article[:receiptWidth]
	}
	return fmt.Sprintf("%s %d.%02d", article, cents/100, cents%100)
}
