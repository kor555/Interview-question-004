package rest

import (
	"api/configs"
	initializer "api/init"

	"github.com/gin-gonic/gin"
)

type RouterFactory struct {
	initialization initializer.Initialization
}

func NewRouterFactory(initialization initializer.Initialization) *RouterFactory {
	return &RouterFactory{
		initialization: initialization,
	}
}

func (rf *RouterFactory) CreateRouter(cfg configs.Config) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware(cfg.CORSAllowedOrigins))

	api := router.Group("/api")
	rf.setupHealthCheck(api)
	rf.SetupOccupationRoutes(api)
	rf.SetupUserRoutes(api)

	return router
}

func (rf *RouterFactory) setupHealthCheck(api *gin.RouterGroup) {
	HealthCheck := api.Group("/health")

	HealthCheck.GET("", rf.initialization.HealthHandler.Healthcheck)
	HealthCheck.GET("/version", rf.initialization.HealthHandler.Version)
}

func (rf *RouterFactory) SetupOccupationRoutes(api *gin.RouterGroup) {
	Occupation := api.Group("/occupation")

	Occupation.POST("", rf.initialization.OccupationHandler.CreateOccupation)
	Occupation.GET("", rf.initialization.OccupationHandler.GetAllOccupations)
}

func (rf *RouterFactory) SetupUserRoutes(api *gin.RouterGroup) {
	User := api.Group("/user")

	User.POST("", rf.initialization.UserHandler.SaveUser)
	User.GET("/:id", rf.initialization.UserHandler.GetUserById)
}
