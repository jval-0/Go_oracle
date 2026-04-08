package main

import (
	"log"
	"net/http"
	"testing_GO/api"
	"testing_GO/internal/config"
	"testing_GO/internal/handler"
	"testing_GO/internal/service"

	"github.com/gorilla/mux"

	_ "github.com/godror/godror"
)

func main() {

	config.ConnectDB()
	log.Println("Database Connected successfully")

	customerService := service.NewCustomerService(config.DB)

	customerHandler := handler.NewCustomerHandler(customerService)

	router := mux.NewRouter()

	api.RegisterRoutes(router,customerHandler)
	log.Println("Server started on port 8080")
	log.Fatal(http.ListenAndServe(":8080", router))


}
