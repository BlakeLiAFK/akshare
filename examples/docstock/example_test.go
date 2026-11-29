package docstock_test

import (
	"fmt"
	"log"

	"github.com/BlakeLiAFK/akshare/stock"
)

func Example() {
	bars, err := stock.StockZhAHist("000001", "daily", "20261123", "20261127", "")
	if err != nil {
		log.Fatal(err)
	}
	for _, bar := range bars {
		fmt.Printf("%s  %.2f\n", bar.Date.Format("2006-01-02"), bar.Close)
	}
}
