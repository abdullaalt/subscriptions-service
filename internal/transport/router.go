package transport

import (
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(handler *SubscriptionHandler) *mux.Router {

	r := mux.NewRouter()

	r.HandleFunc("/subscriptions", handler.CreateSubscription).Methods("POST")
	r.HandleFunc("/subscriptions/total-price", handler.TotalPrice).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", handler.GetSubscriptionByID).Methods("GET")
	r.HandleFunc("/subscriptions/{id}", handler.UpdateSubscription).Methods("PUT")
	r.HandleFunc("/subscriptions/{id}", handler.DeleteSubscription).Methods("DELETE")
	r.HandleFunc("/subscriptions", handler.ListSubscriptions).Methods("GET")

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	return r

}
