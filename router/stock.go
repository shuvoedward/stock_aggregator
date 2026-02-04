package router

import (
	"encoding/json"
	"net/http"
	"shuvoedward/stock_data_aggregation/models"
	"shuvoedward/stock_data_aggregation/service"
)

func postStock(w http.ResponseWriter, r *http.Request) {
	var stock models.Stock
	err := json.NewDecoder(r.Body).Decode(&stock)
	if err != nil {

	}

	service.StoreStock(r.Context(), &stock, 64)
}
