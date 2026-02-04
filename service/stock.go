package service

import (
	"context"
	"shuvoedward/stock_data_aggregation/models"
)

// data comes, hash the symbol

func computeHash(s string, numOfShards uint32) (uint32, error) {
	index, err := hash(s, numOfShards)
	if err != nil {
		return 0, err
	}

	return index, nil
}

func StoreStock(ctx context.Context, stock *models.Stock, numOfShards uint32) error {

	agg := ctx.Value(models.AggregatorKey).(*models.Aggregator)

	index, err := computeHash(stock.Symbol, numOfShards)
	if err != nil {
		return err
	}

	agg.Insert(index, stock)

	return err
}
