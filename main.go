package main

import (
	"log"
	"shuvoedward/stock_data_aggregation/cmd/api"
)

func main() {
	err := api.NewMain()
	if err != nil {
		log.Fatal(err)
	}
}
