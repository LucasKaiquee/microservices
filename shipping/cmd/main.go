package main

import (
	"log"

	"github.com/LucasKaiquee/microservices/shipping/config"
	"github.com/LucasKaiquee/microservices/shipping/internal/adapters/db"
	"github.com/LucasKaiquee/microservices/shipping/internal/adapters/grpc"
	"github.com/LucasKaiquee/microservices/shipping/internal/application/core/api"
)

func main() {
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("Failed to connect to database. Error: %v", err)
	}

	application := api.NewApplication(dbAdapter)
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())

	grpcAdapter.Run()
}
