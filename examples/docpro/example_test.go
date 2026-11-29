package docpro_test

import (
	"fmt"
	"log"

	"github.com/BlakeLiAFK/akshare/pro"
)

func Example() {
	// 预先配置 AKSHARE_TOKEN；不要把凭据写进源码。
	client, err := pro.ProApi("")
	if err != nil {
		log.Fatal(err)
	}
	data, err := client.VarietyAll()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
