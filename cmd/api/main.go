package api

import (
	"shuvoedward/stock_data_aggregation/models"
	"shuvoedward/stock_data_aggregation/router"
	"shuvoedward/stock_data_aggregation/server"
)

func NewMain() error {

	// setup the aggregator and pass it to context
	var numOfShards uint32 = 64
	agg := models.NewAggregator(numOfShards)

	r := router.Routes(agg)

	err := server.Serve(r)
	if err != nil {
		return err
	}

	return nil
}
