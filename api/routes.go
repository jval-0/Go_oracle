package api

import (
	"testing_GO/internal/handler"

	"github.com/gorilla/mux"
)

func RegisterRoutes(router *mux.Router, customerHandler *handler.CustomerHandler) {
	router.HandleFunc("/customers", customerHandler.CreateCustomer).Methods("POST")
	router.HandleFunc("/allcustomers", customerHandler.GetAllCustomers).Methods("GET")
	router.HandleFunc("/customer", customerHandler.GetCustomerByID).Methods("GET")
}
