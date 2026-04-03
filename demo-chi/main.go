package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mayerstrk/proto-cue-ts-lab/demo-chi/domain"
)

func main() {
	r := chi.NewRouter()
	r.Post("/offers", func(w http.ResponseWriter, r *http.Request) {
		var request domain.CreateOfferRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := domain.ValidateCreateOfferRequest(request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		response, err := domain.ProxyCreateOffer(request)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	})

	log.Fatal(http.ListenAndServe(":8080", r))
}
