package main

import (
	"fmt"
	"log"
	"net/http"

	"subscriptions-service/internal/config"
	"subscriptions-service/internal/database"
	"subscriptions-service/internal/infrastructure/pg"
	"subscriptions-service/internal/service"
	"subscriptions-service/internal/transport"

	_ "subscriptions-service/docs"
)

func main() {

	config.LoadConfig()
	database.Connect()

	repo := pg.NewPostgresSubscriptionRepository(database.DB)

	service := service.NewSubscriptionService(repo)

	handler := transport.NewSubscriptionHandler(service)

	r := transport.NewRouter(handler)

	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))

}
