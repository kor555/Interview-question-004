package main

import (
	"api/configs"
	initializer "api/init"
	"api/internal/rest"
	"log"
	"os"
)

func main() {
	// Load the configuration
	_, err := configs.InitConfig() // ← Initialize once, before anything else
	if err != nil {
		log.Println("Unable to load config", err)
		os.Exit(0)
	}

	// Initialize dependencies
	initialization := initializer.Init(configs.AppConfig)

	// Initialize the router factory
	routerFactory := rest.NewRouterFactory(*initialization)

	// Create a new router
	router := routerFactory.CreateRouter(configs.AppConfig)
	//router := routerFactory.CreateRouter()

	// Run the server
	if err := router.Run(":8080"); err != nil {
		log.Println("Error starting server: ", err)
	}
}
