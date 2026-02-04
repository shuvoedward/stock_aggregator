package router

import (
	"context"
	"net/http"
	"shuvoedward/stock_data_aggregation/models"

	"github.com/go-chi/chi/v5"
)

func Routes(agg *models.Aggregator) *chi.Mux {
	r := chi.NewRouter()

	r.Use(withAggregator(agg))

	r.Post("/", postStock)

	return r
}

func withAggregator(agg *models.Aggregator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), models.AggregatorKey, agg)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
