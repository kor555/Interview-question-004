package initializer

import (
	"api/configs"
	"api/internal/core/handler"
	"api/internal/core/repo"
	"api/internal/core/service"
	"api/pkg/db"
	"log"
	"os"
)

// Initialization struct to hold dependencies
type Initialization struct {
	HealthHandler     *handler.HttpHealthHandler
	OccupationHandler *handler.HttpOccupationHandler
	UserHandler       *handler.HttpUserHandler
}

// Init function to initialize dependencies
func Init(cfg configs.Config) *Initialization {

	// Connect to the database
	database, err := db.ConnectToDB(cfg)
	if err != nil {
		log.Println("Unable to connect to the database:", err)
		os.Exit(1)
	}

	// Health Check
	HealthHandler := handler.NewHealthHandler()

	// Repository
	OccupationRepository := repo.NewOccupationRepository(database)
	UserRepository := repo.NewUserRepository(database)

	// Service
	OccupationService := service.NewOccupationService(OccupationRepository)
	UserService := service.NewUserService(UserRepository)

	// Handler
	OccupationHandler := handler.NewOccupationHandler(OccupationService)
	UserHandler := handler.NewUserHandler(UserService)

	return &Initialization{
		HealthHandler:     HealthHandler,
		OccupationHandler: OccupationHandler,
		UserHandler:       UserHandler,
	}

}
