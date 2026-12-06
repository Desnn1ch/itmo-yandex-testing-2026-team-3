package delivery

import (
	"encoding/json"
	"errors"
	"net/http"
)

func NewHandler(service *Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{orderID}/delivery-quote", func(w http.ResponseWriter, r *http.Request) {
		quote, err := service.QuoteDelivery(r.Context(), r.PathValue("orderID"))
		if err != nil {
			switch {
			case errors.Is(err, ErrGeoUnavailable):
				http.Error(w, ErrGeoUnavailable.Error(), http.StatusBadGateway)
			case errors.Is(err, ErrOrderNotFound):
				http.Error(w, ErrOrderNotFound.Error(), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if quote.Refusal != nil {
			response := struct {
				OrderID string `json:"order_id"`
				*Refusal
			}{quote.OrderID, quote.Refusal}
			_ = json.NewEncoder(w).Encode(response)
			return
		}

		response := struct {
			OrderID      string `json:"order_id"`
			Zone         Zone   `json:"zone"`
			WeightGrams  int64  `json:"weight_g"`
			DeliveryCost int64  `json:"delivery_cost"`
		}{quote.OrderID, quote.Offer.Zone, quote.Offer.WeightGrams, quote.Offer.DeliveryCost}
		_ = json.NewEncoder(w).Encode(response)
	})
	return mux
}
